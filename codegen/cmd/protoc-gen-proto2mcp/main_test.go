package main

import (
	"testing"

	"github.com/protocgen/proto2mcp/codegen/pkg/extract"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func strPtr(s string) *string { return &s }

func TestBuildServiceEmitInfo_ConnectClientLayout(t *testing.T) {
	fd := &descriptorpb.FileDescriptorProto{
		Name:    strPtr("azra/analytics/v1/clinical_analytics_service.proto"),
		Package: strPtr("azra.analytics.v1"),
		Syntax:  strPtr("proto3"),
		Options: &descriptorpb.FileOptions{
			GoPackage: strPtr("github.com/example/gen/azra/analytics/v1;analyticsv1"),
		},
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: strPtr("QueryRequest")},
			{Name: strPtr("QueryResponse")},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			{
				Name: strPtr("ClinicalAnalyticsQueryService"),
				Method: []*descriptorpb.MethodDescriptorProto{
					{
						Name:       strPtr("Query"),
						InputType:  strPtr(".azra.analytics.v1.QueryRequest"),
						OutputType: strPtr(".azra.analytics.v1.QueryResponse"),
					},
				},
			},
		},
	}

	plugin, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		ProtoFile:      []*descriptorpb.FileDescriptorProto{fd},
		FileToGenerate: []string{fd.GetName()},
	})
	if err != nil {
		t.Fatalf("protogen.Options.New failed: %v", err)
	}

	file := plugin.FilesByPath[fd.GetName()]
	svc := file.Services[0]
	svcIR := extract.ServiceIR{
		Name:     svc.GoName,
		FullName: string(svc.Desc.FullName()),
		Options:  extract.ServiceOptions{GenerateConnect: true},
	}

	outPkg := string(file.GoPackageName) + "mcp"
	outImport := string(file.GoImportPath) + "/" + outPkg
	info := buildServiceEmitInfo(svcIR, svc, file, outPkg, outImport)
	if info.GoPackage != "analyticsv1mcp" {
		t.Errorf("GoPackage = %q, want %q", info.GoPackage, "analyticsv1mcp")
	}
	if info.GoImportPath != outImport {
		t.Errorf("GoImportPath = %q, want %q", info.GoImportPath, outImport)
	}
	wantImport := "github.com/example/gen/azra/analytics/v1/analyticsv1connect"
	if info.ConnectImportPath != wantImport {
		t.Errorf("ConnectImportPath = %q, want %q", info.ConnectImportPath, wantImport)
	}
	wantType := "ClinicalAnalyticsQueryServiceClient"
	if info.ConnectClientType != wantType {
		t.Errorf("ConnectClientType = %q, want %q", info.ConnectClientType, wantType)
	}
}
