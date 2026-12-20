package emit

import (
	"strings"

	"github.com/dave/jennifer/jen"
)

// generateConnectForwarder generates:
//
//	// ForwardToConnect creates a <ServiceName>MCPHandler that forwards
//	// MCP tool calls to a ConnectRPC client.
//	func <ServiceName>ForwardToConnect(client <pkg>connect.<ServiceName>Client, opts ...mcpruntime.Option) <ServiceName>MCPHandler
//
// This is opt-in and only generated when requested.
func generateConnectForwarder(f *jen.File, info ServiceEmitInfo) {
	funcName := info.Service.Name + "ForwardToConnect"
	handlerName := info.Service.Name + "MCPHandler"
	clientTypeName := info.ConnectClientType
	if clientTypeName == "" {
		clientTypeName = info.Service.Name + "Client"
	}

	// Follow standard protoc-gen-connect-go layout: <GoImportPath>/<GoPackage>connect.<ServiceName>Client.
	connectImportPath := info.ConnectImportPath
	if connectImportPath == "" {
		if info.GoPackage != "" {
			connectImportPath = strings.TrimSuffix(info.GoImportPath, "/") + "/" + info.GoPackage + "connect"
		} else {
			connectImportPath = info.GoImportPath
		}
	}
	clientInterface := jen.Qual(connectImportPath, clientTypeName)

	structName := "connectForwarder" + info.Service.Name

	if len(info.Tools) == 0 {
		f.Type().Id(structName).Struct(
			jen.Id("client").Add(clientInterface),
		)

		f.Commentf("%s creates a %s that forwards MCP tool calls to a ConnectRPC client.", funcName, handlerName)
		f.Func().Id(funcName).Params(
			jen.Id("client").Add(clientInterface),
			jen.Id("opts").Op("...").Qual(runtimePkg, "Option"),
		).Id(handlerName).Block(
			jen.Return(jen.Op("&").Id(structName).Values(jen.Dict{
				jen.Id("client"): jen.Id("client"),
			})),
		)
		return
	}

	f.Type().Id(structName).Struct(
		jen.Id("client").Add(clientInterface),
		jen.Id("headerAllowlist").Map(jen.String()).Bool(),
	)

	f.Commentf("%s creates a %s that forwards MCP tool calls to a ConnectRPC client.", funcName, handlerName)
	f.Func().Id(funcName).Params(
		jen.Id("client").Add(clientInterface),
		jen.Id("opts").Op("...").Qual(runtimePkg, "Option"),
	).Id(handlerName).Block(
		jen.Id("cfg").Op(":=").Qual(runtimePkg, "NewConfig").Call(jen.Id("opts").Op("...")),
		jen.Id("allowlist").Op(":=").Id("cfg").Dot("HeaderAllowlist").Call(),
		jen.If(jen.Id("allowlist").Op("==").Nil()).Block(
			jen.Id("allowlist").Op("=").Qual(runtimePkg, "DefaultHeaderAllowlist"),
		),
		jen.Return(jen.Op("&").Id(structName).Values(jen.Dict{
			jen.Id("client"):          jen.Id("client"),
			jen.Id("headerAllowlist"): jen.Id("allowlist"),
		})),
	)

	for _, t := range info.Tools {
		f.Func().Params(
			jen.Id("f").Op("*").Id(structName),
		).Id(t.Tool.MethodName).Params(
			jen.Id("ctx").Qual("context", "Context"),
			jen.Id("req").Op("*").Qual(t.InputType.ImportPath, t.InputType.TypeName),
		).Params(
			jen.Op("*").Qual(t.OutputType.ImportPath, t.OutputType.TypeName),
			jen.Error(),
		).Block(
			jen.Id("connectReq").Op(":=").Qual(connectPkg, "NewRequest").Call(jen.Id("req")),
			// Propagate headers from context (e.g., auth tokens, trace IDs).
			jen.If(
				jen.Id("headers").Op(":=").Qual(runtimePkg, "HeadersFromContext").Call(jen.Id("ctx")),
				jen.Id("headers").Op("!=").Nil(),
			).Block(
				jen.Id("filtered").Op(":=").Qual(runtimePkg, "FilterHeaders").Call(jen.Id("headers"), jen.Id("f").Dot("headerAllowlist")),
				jen.For(
					jen.List(jen.Id("k"), jen.Id("vals")).Op(":=").Range().Id("filtered"),
				).Block(
					jen.For(
						jen.List(jen.Id("_"), jen.Id("v")).Op(":=").Range().Id("vals"),
					).Block(
						jen.Id("connectReq").Dot("Header").Call().Dot("Add").Call(jen.Id("k"), jen.Id("v")),
					),
				),
			),
			jen.List(jen.Id("resp"), jen.Err()).Op(":=").Id("f").Dot("client").Dot(t.Tool.MethodName).Call(
				jen.Id("ctx"),
				jen.Id("connectReq"),
			),
			jen.If(jen.Err().Op("!=").Nil()).Block(
				jen.Return(jen.Nil(), jen.Err()),
			),
			jen.Return(jen.Id("resp").Dot("Msg"), jen.Nil()),
		)
	}
}
