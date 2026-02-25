package grpc

type GetDITRequest struct {
	Did string
}

type GetDITResponse struct {
	Dit string
}

type CreateDITRequest struct {
	Dit string
}

type CreateDITResponse struct {
	Did string
}

type UpdateDITRequest struct {
	Dit string
}

type UpdateDITResponse struct {
	Success bool
}

type DeleteDITRequest struct {
	Did string
}

type DeleteDITResponse struct {
	Success bool
}

type ListDITsRequest struct {
	Type   string
	Limit  int32
	Offset int32
}

type ListDITsResponse struct {
	Dits []string
}

type AddActionRequest struct {
	Did    string
	Action string
}

type AddActionResponse struct {
	Success bool
}

type StoreAttestationRequest struct {
	Attestation string
}

type StoreAttestationResponse struct {
	Success bool
}

type GetAttestationRequest struct {
	Id string
}

type GetAttestationResponse struct {
	Attestation string
}

type RevokeAttestationRequest struct {
	Id     string
	Reason string
}

type RevokeAttestationResponse struct {
	Success bool
}

type DITStoreServiceServer interface {
	GetDIT(ctx interface{}, req *GetDITRequest) (*GetDITResponse, error)
	CreateDIT(ctx interface{}, req *CreateDITRequest) (*CreateDITResponse, error)
	UpdateDIT(ctx interface{}, req *UpdateDITRequest) (*UpdateDITResponse, error)
	DeleteDIT(ctx interface{}, req *DeleteDITRequest) (*DeleteDITResponse, error)
	ListDITs(ctx interface{}, req *ListDITsRequest) (*ListDITsResponse, error)
	AddAction(ctx interface{}, req *AddActionRequest) (*AddActionResponse, error)
	StoreAttestation(ctx interface{}, req *StoreAttestationRequest) (*StoreAttestationResponse, error)
	GetAttestation(ctx interface{}, req *GetAttestationRequest) (*GetAttestationResponse, error)
	RevokeAttestation(ctx interface{}, req *RevokeAttestationRequest) (*RevokeAttestationResponse, error)
}

type UnimplementedDITStoreServiceServer struct{}

func (UnimplementedDITStoreServiceServer) GetDIT(ctx interface{}, req *GetDITRequest) (*GetDITResponse, error) {
	return nil, nil
}
func (UnimplementedDITStoreServiceServer) CreateDIT(ctx interface{}, req *CreateDITRequest) (*CreateDITResponse, error) {
	return nil, nil
}
func (UnimplementedDITStoreServiceServer) UpdateDIT(ctx interface{}, req *UpdateDITRequest) (*UpdateDITResponse, error) {
	return nil, nil
}
func (UnimplementedDITStoreServiceServer) DeleteDIT(ctx interface{}, req *DeleteDITRequest) (*DeleteDITResponse, error) {
	return nil, nil
}
func (UnimplementedDITStoreServiceServer) ListDITs(ctx interface{}, req *ListDITsRequest) (*ListDITsResponse, error) {
	return nil, nil
}
func (UnimplementedDITStoreServiceServer) AddAction(ctx interface{}, req *AddActionRequest) (*AddActionResponse, error) {
	return nil, nil
}
func (UnimplementedDITStoreServiceServer) StoreAttestation(ctx interface{}, req *StoreAttestationRequest) (*StoreAttestationResponse, error) {
	return nil, nil
}
func (UnimplementedDITStoreServiceServer) GetAttestation(ctx interface{}, req *GetAttestationRequest) (*GetAttestationResponse, error) {
	return nil, nil
}
func (UnimplementedDITStoreServiceServer) RevokeAttestation(ctx interface{}, req *RevokeAttestationRequest) (*RevokeAttestationResponse, error) {
	return nil, nil
}

func RegisterDITStoreServiceServer(s interface{}, srv DITStoreServiceServer) {}
