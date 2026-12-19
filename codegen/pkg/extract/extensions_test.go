package extract_test

import (
	"testing"

	"github.com/protocgen/proto2mcp/codegen/pkg/extract"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// mcpOptionsFileDescriptor builds a FileDescriptorProto matching
// proto/protocgen/mcp/v1/options.proto for testing dynamic extension resolution.
func mcpOptionsFileDescriptor() *descriptorpb.FileDescriptorProto {
	descFD := protodesc.ToFileDescriptorProto(descriptorpb.File_google_protobuf_descriptor_proto)
	_ = descFD

	return &descriptorpb.FileDescriptorProto{
		Name:       strPtr("protocgen/mcp/v1/options.proto"),
		Package:    strPtr("protocgen.mcp.v1"),
		Syntax:     strPtr("proto3"),
		Dependency: []string{"google/protobuf/descriptor.proto"},
		Options: &descriptorpb.FileOptions{
			GoPackage: strPtr("github.com/protocgen/proto2mcp/gen/protocgen/mcp/v1;mcpv1"),
		},
		Extension: []*descriptorpb.FieldDescriptorProto{
			{
				Name:     strPtr("method"),
				Extendee: strPtr(".google.protobuf.MethodOptions"),
				Number:   int32Ptr(1179),
				Label:    labelPtr(descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL),
				Type:     typePtr(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE),
				TypeName: strPtr(".protocgen.mcp.v1.MethodMCPOptions"),
			},
			{
				Name:     strPtr("service"),
				Extendee: strPtr(".google.protobuf.ServiceOptions"),
				Number:   int32Ptr(1180),
				Label:    labelPtr(descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL),
				Type:     typePtr(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE),
				TypeName: strPtr(".protocgen.mcp.v1.ServiceMCPOptions"),
			},
			{
				Name:     strPtr("file"),
				Extendee: strPtr(".google.protobuf.FileOptions"),
				Number:   int32Ptr(1181),
				Label:    labelPtr(descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL),
				Type:     typePtr(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE),
				TypeName: strPtr(".protocgen.mcp.v1.FileMCPOptions"),
			},
			{
				Name:     strPtr("field"),
				Extendee: strPtr(".google.protobuf.FieldOptions"),
				Number:   int32Ptr(1182),
				Label:    labelPtr(descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL),
				Type:     typePtr(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE),
				TypeName: strPtr(".protocgen.mcp.v1.FieldMCPOptions"),
			},
		},
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: strPtr("MethodMCPOptions"),
				Field: []*descriptorpb.FieldDescriptorProto{
					makeField("tool_name", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					makeField("description", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					makeField("skip", 3, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
					makeField("resource", 4, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
					makeField("resource_uri_template", 5, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					makeField("read_only", 6, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
					makeField("destructive", 7, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
					makeField("version", 8, descriptorpb.FieldDescriptorProto_TYPE_INT32),
					makeField("is_deprecated", 9, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
				},
			},
			{
				Name: strPtr("ServiceMCPOptions"),
				Field: []*descriptorpb.FieldDescriptorProto{
					makeField("tool_name_prefix", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					makeField("description", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					makeField("generate_connect", 3, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
				},
			},
			{
				Name: strPtr("PromptArgument"),
				Field: []*descriptorpb.FieldDescriptorProto{
					makeField("name", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					makeField("description", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					makeField("required", 3, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
				},
			},
			{
				Name: strPtr("PromptTemplate"),
				Field: []*descriptorpb.FieldDescriptorProto{
					makeField("name", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					makeField("description", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING),
					{
						Name:     strPtr("tools"),
						Number:   int32Ptr(3),
						Label:    labelPtr(descriptorpb.FieldDescriptorProto_LABEL_REPEATED),
						Type:     typePtr(descriptorpb.FieldDescriptorProto_TYPE_STRING),
						JsonName: strPtr("tools"),
					},
					{
						Name:     strPtr("arguments"),
						Number:   int32Ptr(4),
						Label:    labelPtr(descriptorpb.FieldDescriptorProto_LABEL_REPEATED),
						Type:     typePtr(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE),
						TypeName: strPtr(".protocgen.mcp.v1.PromptArgument"),
						JsonName: strPtr("arguments"),
					},
				},
			},
			{
				Name: strPtr("FileMCPOptions"),
				Field: []*descriptorpb.FieldDescriptorProto{
					makeField("skip", 1, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
					{
						Name:     strPtr("prompts"),
						Number:   int32Ptr(10),
						Label:    labelPtr(descriptorpb.FieldDescriptorProto_LABEL_REPEATED),
						Type:     typePtr(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE),
						TypeName: strPtr(".protocgen.mcp.v1.PromptTemplate"),
						JsonName: strPtr("prompts"),
					},
				},
			},
			{
				Name: strPtr("FieldMCPOptions"),
				Field: []*descriptorpb.FieldDescriptorProto{
					makeField("resource_key", 1, descriptorpb.FieldDescriptorProto_TYPE_BOOL),
				},
			},
		},
	}
}

func appendWireString(b []byte, num protowire.Number, s string) []byte {
	b = protowire.AppendTag(b, num, protowire.BytesType)
	return protowire.AppendString(b, s)
}

func appendWireBool(b []byte, num protowire.Number, v bool) []byte {
	b = protowire.AppendTag(b, num, protowire.VarintType)
	return protowire.AppendVarint(b, protowire.EncodeBool(v))
}

func appendWireMsg(b []byte, num protowire.Number, sub []byte) []byte {
	b = protowire.AppendTag(b, num, protowire.BytesType)
	return protowire.AppendBytes(b, sub)
}

// roundtripOptions serializes opts with raw extension bytes attached so they
// arrive in ProtoReflect().GetUnknown(), mirroring how protogen.Options.Run
// decodes CodeGeneratorRequest when protocgen.mcp.v1 is not in GlobalTypes.
func roundtripOptions[T proto.Message](t *testing.T, msg T, unknown []byte) T {
	t.Helper()
	msg.ProtoReflect().SetUnknown(unknown)
	wire, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal options: %v", err)
	}
	fresh := msg.ProtoReflect().New().Interface().(T)
	if err := proto.Unmarshal(wire, fresh); err != nil {
		t.Fatalf("unmarshal options: %v", err)
	}
	return fresh
}

func TestFromPlugin_ResolvesUnknownMCPExtensions(t *testing.T) {
	descriptorFD := protodesc.ToFileDescriptorProto(descriptorpb.File_google_protobuf_descriptor_proto)
	mcpOptsFD := mcpOptionsFileDescriptor()

	// Encode file extension (1181): prompts = [{name: "analyze", description: "Run analysis", tools: ["custom_read"], arguments: [{name: "tenant", required: true}]}]
	var argWire []byte
	argWire = appendWireString(argWire, 1, "tenant")
	argWire = appendWireBool(argWire, 3, true)
	var promptWire []byte
	promptWire = appendWireString(promptWire, 1, "analyze")
	promptWire = appendWireString(promptWire, 2, "Run analysis")
	promptWire = appendWireString(promptWire, 3, "custom_read")
	promptWire = appendWireMsg(promptWire, 4, argWire)
	var fileExtWire []byte
	fileExtWire = appendWireMsg(fileExtWire, 10, promptWire)
	fileOpts := roundtripOptions(t, &descriptorpb.FileOptions{
		GoPackage: strPtr("github.com/example/analytics/v1;analyticsv1"),
	}, appendWireMsg(nil, 1181, fileExtWire))

	// Encode service extension (1180): description = "Analytics svc", generate_connect = true
	var svcExtWire []byte
	svcExtWire = appendWireString(svcExtWire, 1, "an")
	svcExtWire = appendWireString(svcExtWire, 2, "Analytics svc")
	svcExtWire = appendWireBool(svcExtWire, 3, true)
	svcOpts := roundtripOptions(t, &descriptorpb.ServiceOptions{}, appendWireMsg(nil, 1180, svcExtWire))

	// Encode method extension (1179) for ReadData: tool_name = "custom_read", description = "Custom desc", read_only = true
	var readExtWire []byte
	readExtWire = appendWireString(readExtWire, 1, "custom_read")
	readExtWire = appendWireString(readExtWire, 2, "Custom desc")
	readExtWire = appendWireBool(readExtWire, 6, true)
	readOpts := roundtripOptions(t, &descriptorpb.MethodOptions{}, appendWireMsg(nil, 1179, readExtWire))

	// Encode unrelated unknown extension (50001) alongside MCP extension (1179) on DeleteData: skip = true
	var skipExtWire []byte
	skipExtWire = appendWireBool(skipExtWire, 3, true)
	var skipUnknown []byte
	skipUnknown = appendWireMsg(skipUnknown, 50001, appendWireString(nil, 1, "unrelated"))
	skipUnknown = appendWireMsg(skipUnknown, 1179, skipExtWire)
	skipOpts := roundtripOptions(t, &descriptorpb.MethodOptions{}, skipUnknown)

	// Encode method extension (1179) for DeleteDataDestructive: destructive = true (uses service prefix)
	var delExtWire []byte
	delExtWire = appendWireBool(delExtWire, 7, true)
	delOpts := roundtripOptions(t, &descriptorpb.MethodOptions{}, appendWireMsg(nil, 1179, delExtWire))

	// Encode field extension (1182): resource_key = true
	var fieldExtWire []byte
	fieldExtWire = appendWireBool(fieldExtWire, 1, true)
	fieldOpts := roundtripOptions(t, &descriptorpb.FieldOptions{}, appendWireMsg(nil, 1182, fieldExtWire))

	tenantField := makeField("tenant_id", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING)
	tenantField.JsonName = strPtr("tenantId")
	tenantField.Options = fieldOpts

	svcFD := &descriptorpb.FileDescriptorProto{
		Name:       strPtr("example/analytics/v1/service.proto"),
		Package:    strPtr("example.analytics.v1"),
		Syntax:     strPtr("proto3"),
		Dependency: []string{"protocgen/mcp/v1/options.proto"},
		Options:    fileOpts,
		MessageType: []*descriptorpb.DescriptorProto{
			makeSimpleMessage("ReadRequest", tenantField),
			makeSimpleMessage("ReadResponse"),
			makeSimpleMessage("EmptyRequest"),
			makeSimpleMessage("EmptyResponse"),
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			{
				Name:    strPtr("AnalyticsService"),
				Options: svcOpts,
				Method: []*descriptorpb.MethodDescriptorProto{
					{
						Name:       strPtr("ReadData"),
						InputType:  strPtr(".example.analytics.v1.ReadRequest"),
						OutputType: strPtr(".example.analytics.v1.ReadResponse"),
						Options:    readOpts,
					},
					{
						Name:       strPtr("HiddenQuery"),
						InputType:  strPtr(".example.analytics.v1.EmptyRequest"),
						OutputType: strPtr(".example.analytics.v1.EmptyResponse"),
						Options:    skipOpts,
					},
					{
						Name:       strPtr("DeleteData"),
						InputType:  strPtr(".example.analytics.v1.EmptyRequest"),
						OutputType: strPtr(".example.analytics.v1.EmptyResponse"),
						Options:    delOpts,
					},
				},
			},
		},
	}

	req := &pluginpb.CodeGeneratorRequest{
		ProtoFile: []*descriptorpb.FileDescriptorProto{
			descriptorFD,
			mcpOptsFD,
			svcFD,
		},
		FileToGenerate: []string{"example/analytics/v1/service.proto"},
	}

	plugin, err := protogen.Options{}.New(req)
	if err != nil {
		t.Fatalf("protogen.Options.New failed: %v", err)
	}

	fileIRs, err := extract.FromPlugin(plugin)
	if err != nil {
		t.Fatalf("FromPlugin failed: %v", err)
	}
	if len(fileIRs) != 1 {
		t.Fatalf("expected 1 FileIR, got %d", len(fileIRs))
	}

	fileIR := fileIRs[0]
	if fileIR.Skip {
		t.Fatal("expected file Skip=false")
	}
	if len(fileIR.Prompts) != 1 {
		t.Fatalf("expected 1 prompt, got %d", len(fileIR.Prompts))
	}
	if fileIR.Prompts[0].Name != "analyze" || len(fileIR.Prompts[0].Tools) != 1 || fileIR.Prompts[0].Tools[0] != "custom_read" {
		t.Errorf("unexpected prompt: %+v", fileIR.Prompts[0])
	}
	if len(fileIR.Prompts[0].Arguments) != 1 || fileIR.Prompts[0].Arguments[0].Name != "tenant" || !fileIR.Prompts[0].Arguments[0].Required {
		t.Errorf("unexpected prompt arguments: %+v", fileIR.Prompts[0].Arguments)
	}

	if len(fileIR.Services) != 1 {
		t.Fatalf("expected 1 service, got %d", len(fileIR.Services))
	}
	svc := fileIR.Services[0]
	if !svc.Options.GenerateConnect {
		t.Error("expected GenerateConnect=true")
	}
	if svc.Description != "Analytics svc" {
		t.Errorf("expected service description %q, got %q", "Analytics svc", svc.Description)
	}
	if svc.Options.ToolNamePrefix != "an" {
		t.Errorf("expected tool_name_prefix %q, got %q", "an", svc.Options.ToolNamePrefix)
	}

	// HiddenQuery must be excluded by skip: true.
	if len(svc.Tools) != 2 {
		t.Fatalf("expected 2 tools (HiddenQuery skipped), got %d: %+v", len(svc.Tools), svc.Tools)
	}

	readTool := svc.Tools[0]
	if readTool.Name != "custom_read" {
		t.Errorf("expected tool_name %q, got %q", "custom_read", readTool.Name)
	}
	if readTool.Description != "Custom desc" {
		t.Errorf("expected description %q, got %q", "Custom desc", readTool.Description)
	}
	if !readTool.IsReadOnly {
		t.Error("expected read_only=true")
	}
	if len(readTool.ResourceKeys) != 1 || readTool.ResourceKeys[0] != "tenantId" {
		t.Errorf("expected resource_keys [tenantId], got %v", readTool.ResourceKeys)
	}

	delTool := svc.Tools[1]
	if delTool.Name != "an_DeleteData" {
		t.Errorf("expected prefixed tool name %q, got %q", "an_DeleteData", delTool.Name)
	}
	if !delTool.IsDestructive {
		t.Error("expected destructive=true")
	}
}

func TestFromPlugin_FileSkipExtension(t *testing.T) {
	descriptorFD := protodesc.ToFileDescriptorProto(descriptorpb.File_google_protobuf_descriptor_proto)
	mcpOptsFD := mcpOptionsFileDescriptor()

	fileExtWire := appendWireBool(nil, 1, true)
	fileOpts := roundtripOptions(t, &descriptorpb.FileOptions{
		GoPackage: strPtr("github.com/example/skip/v1;skipv1"),
	}, appendWireMsg(nil, 1181, fileExtWire))

	svcFD := &descriptorpb.FileDescriptorProto{
		Name:       strPtr("example/skip/v1/skip.proto"),
		Package:    strPtr("example.skip.v1"),
		Syntax:     strPtr("proto3"),
		Dependency: []string{"protocgen/mcp/v1/options.proto"},
		Options:    fileOpts,
		MessageType: []*descriptorpb.DescriptorProto{
			makeSimpleMessage("Req"),
			makeSimpleMessage("Resp"),
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			{
				Name: strPtr("SkippedService"),
				Method: []*descriptorpb.MethodDescriptorProto{
					makeMethod("Ping", ".example.skip.v1.Req", ".example.skip.v1.Resp"),
				},
			},
		},
	}

	req := &pluginpb.CodeGeneratorRequest{
		ProtoFile:      []*descriptorpb.FileDescriptorProto{descriptorFD, mcpOptsFD, svcFD},
		FileToGenerate: []string{"example/skip/v1/skip.proto"},
	}

	plugin, err := protogen.Options{}.New(req)
	if err != nil {
		t.Fatalf("protogen.Options.New failed: %v", err)
	}

	fileIRs, err := extract.FromPlugin(plugin)
	if err != nil {
		t.Fatalf("FromPlugin failed: %v", err)
	}
	if len(fileIRs) != 1 || !fileIRs[0].Skip {
		t.Fatalf("expected 1 skipped FileIR, got %+v", fileIRs)
	}
}
