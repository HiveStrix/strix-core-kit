// Package authorizationv1 es un puente: el código vive en github.com/HiveStrix/strix-kit/gen/authorization/v1
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package authorizationv1

import kit "github.com/HiveStrix/strix-kit/gen/authorization/v1"

type (
	AuthorizationServiceClient              = kit.AuthorizationServiceClient
	AuthorizationServiceServer              = kit.AuthorizationServiceServer
	BatchCheckPermissionRequest             = kit.BatchCheckPermissionRequest
	BatchCheckPermissionResponse            = kit.BatchCheckPermissionResponse
	CheckPermissionRequest                  = kit.CheckPermissionRequest
	CheckPermissionResponse                 = kit.CheckPermissionResponse
	DecisionStep                            = kit.DecisionStep
	UnimplementedAuthorizationServiceServer = kit.UnimplementedAuthorizationServiceServer
	UnsafeAuthorizationServiceServer        = kit.UnsafeAuthorizationServiceServer
)

const (
	AuthorizationService_BatchCheckPermission_FullMethodName = kit.AuthorizationService_BatchCheckPermission_FullMethodName
	AuthorizationService_CheckPermission_FullMethodName      = kit.AuthorizationService_CheckPermission_FullMethodName
)

var (
	AuthorizationService_ServiceDesc          = kit.AuthorizationService_ServiceDesc
	File_authorization_v1_authorization_proto = kit.File_authorization_v1_authorization_proto
)

var (
	NewAuthorizationServiceClient      = kit.NewAuthorizationServiceClient
	RegisterAuthorizationServiceServer = kit.RegisterAuthorizationServiceServer
)
