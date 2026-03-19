package types

// Code generated from swagger.yaml (Swagger 2.0) by internal tooling for the SDK.
// DO NOT EDIT MANUALLY unless you also update the generator.

type AccessRuleTarget string

const (
	AccessRuleTargetIP      AccessRuleTarget = "ip"
	AccessRuleTargetCountry AccessRuleTarget = "country"
)

type AccessRuleMode string

const (
	AccessRuleModeChallenge AccessRuleMode = "challenge"
	AccessRuleModeBlock     AccessRuleMode = "block"
	AccessRuleModeAllow     AccessRuleMode = "allow"
)

type DomainDNSMethod string

const (
	DomainDNSMethodAuto   DomainDNSMethod = "auto"
	DomainDNSMethodFile   DomainDNSMethod = "file"
	DomainDNSMethodManual DomainDNSMethod = "manual"
	DomainDNSMethodSource DomainDNSMethod = "source"
)

type DomainMatchMode string

const (
	DomainMatchModeContains                DomainMatchMode = "contains"
	DomainMatchModeStartsWith              DomainMatchMode = "starts_with"
	DomainMatchModeEndsWith                DomainMatchMode = "ends_with"
	DomainMatchModeNotEqual                DomainMatchMode = "not_equal"
	DomainMatchModeEqual                   DomainMatchMode = "equal"
	DomainMatchModeStartsWithCaseSensitive DomainMatchMode = "starts_with_case_sensitive"
	DomainMatchModeEndsWithCaseSensitive   DomainMatchMode = "ends_with_case_sensitive"
	DomainMatchModeContainsCaseSensitive   DomainMatchMode = "contains_case_sensitive"
)

type ApiResponseStatus struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type ApiErrorStatus struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type ResponseMeta struct {
	RequestID string `json:"request_id,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

type PaginationMeta struct {
	Items    int `json:"items,omitempty"`
	Page     int `json:"page,omitempty"`
	PageSize int `json:"page_size,omitempty"`
	Total    int `json:"total,omitempty"`
}

type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message,omitempty"`
}

type ErrorBody struct {
	Details []ErrorDetail `json:"details,omitempty"`
	Message string        `json:"message,omitempty"`
	Type    string        `json:"type,omitempty"`
}

type ApiErrorResponse struct {
	Error  ErrorBody      `json:"error,omitempty"`
	Meta   ResponseMeta   `json:"meta,omitempty"`
	Status ApiErrorStatus `json:"status,omitempty"`
}

type BasicPayload struct {
	Acknowledged bool `json:"acknowledged,omitempty"`
}

type ActionAckResponse struct {
	Meta    ResponseMeta      `json:"meta,omitempty"`
	Payload BasicPayload      `json:"payload,omitempty"`
	Status  ApiResponseStatus `json:"status,omitempty"`
}

type SuccessResponse struct {
	Message string `json:"message,omitempty"`
}

type OperationResultPayload struct {
	Result SuccessResponse `json:"result,omitempty"`
}

type OperationResultResponse struct {
	Meta    ResponseMeta           `json:"meta,omitempty"`
	Payload OperationResultPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus      `json:"status,omitempty"`
}

type SyncStatus struct {
	Status string `json:"status,omitempty"`
}

type SyncStatePayload struct {
	Sync SyncStatus `json:"sync,omitempty"`
}

type SyncStateResponse struct {
	Meta    ResponseMeta      `json:"meta,omitempty"`
	Payload SyncStatePayload  `json:"payload,omitempty"`
	Status  ApiResponseStatus `json:"status,omitempty"`
}

type CreateAccessRuleConfiguration struct {
	Target AccessRuleTarget `json:"target"`
	Value  string           `json:"value"`
}

type CreateAccountAccessRuleRequest struct {
	Configuration CreateAccessRuleConfiguration `json:"configuration"`
	Mode          AccessRuleMode                `json:"mode"`
	Notes         string                        `json:"notes,omitempty"`
}

type CreateDomainAccessRuleRequest struct {
	Configuration CreateAccessRuleConfiguration `json:"configuration"`
	Mode          AccessRuleMode                `json:"mode"`
	Notes         string                        `json:"notes,omitempty"`
}

type DomainAccount struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type ResponseDomainRecord struct {
	Account             DomainAccount `json:"account,omitempty"`
	GroupID             int           `json:"group_id,omitempty"`
	ID                  string        `json:"id,omitempty"`
	Name                string        `json:"name,omitempty"`
	AssignedNameservers []string      `json:"assigned_nameservers,omitempty"`
	OriginalNameservers []string      `json:"original_nameservers,omitempty"`
}

type ResponseDomainID struct {
	ID string `json:"id,omitempty"`
}

type DomainPayload struct {
	Domain ResponseDomainRecord `json:"domain,omitempty"`
}

type DomainResponse struct {
	Meta    ResponseMeta      `json:"meta,omitempty"`
	Payload DomainPayload     `json:"payload,omitempty"`
	Status  ApiResponseStatus `json:"status,omitempty"`
}

type DomainListPayload struct {
	Items      []ResponseDomainRecord `json:"items,omitempty"`
	Pagination PaginationMeta         `json:"pagination,omitempty"`
}

type DomainListResponse struct {
	Meta    ResponseMeta      `json:"meta,omitempty"`
	Payload DomainListPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus `json:"status,omitempty"`
}

type DomainListAllResponse struct {
	Meta    ResponseMeta      `json:"meta,omitempty"`
	Payload DomainListPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus `json:"status,omitempty"`
}

type DomainRemovalPayload struct {
	Domain ResponseDomainID `json:"domain,omitempty"`
}

type DomainRemovalResponse struct {
	Meta    ResponseMeta         `json:"meta,omitempty"`
	Payload DomainRemovalPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus    `json:"status,omitempty"`
}

type ResponseDomainSetting struct {
	ID    string `json:"id,omitempty"`
	Value string `json:"value,omitempty"`
}

type DomainSettingPayload struct {
	Setting ResponseDomainSetting `json:"setting,omitempty"`
}

type DomainSettingResponse struct {
	Meta    ResponseMeta         `json:"meta,omitempty"`
	Payload DomainSettingPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus    `json:"status,omitempty"`
}

type CreateDomainRequest struct {
	Name           string           `json:"name"`
	GroupID        *int             `json:"group_id,omitempty"`
	DNSMethod      *DomainDNSMethod `json:"dns_method,omitempty"`
	DNSFileContent string           `json:"dns_file_content,omitempty"`
	SourceDomainID string           `json:"source_domain_id,omitempty"`
}

type UpdateDomainSettingRequest struct {
	Value string `json:"value,omitempty"`
}

type DomainDNSRecord struct {
	Comment string `json:"comment,omitempty"`
	Content string `json:"content,omitempty"`
	ID      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	Proxied bool   `json:"proxied,omitempty"`
	TTL     int    `json:"ttl,omitempty"`
	Type    string `json:"type,omitempty"`
}

type BatchDNSDelete struct {
	ID string `json:"id,omitempty"`
}

type BatchDNSUpdate struct {
	Comment string `json:"comment,omitempty"`
	Content string `json:"content,omitempty"`
	ID      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	Proxied *bool  `json:"proxied,omitempty"`
	TTL     int    `json:"ttl,omitempty"`
	Type    string `json:"type,omitempty"`
}

type BatchDNSCreate struct {
	Comment string `json:"comment,omitempty"`
	Content string `json:"content,omitempty"`
	ID      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	Proxied *bool  `json:"proxied,omitempty"`
	TTL     int    `json:"ttl,omitempty"`
	Type    string `json:"type,omitempty"`
}

type BatchDNSReplace struct {
	Comment string `json:"comment,omitempty"`
	Content string `json:"content,omitempty"`
	ID      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	Proxied *bool  `json:"proxied,omitempty"`
	TTL     int    `json:"ttl,omitempty"`
	Type    string `json:"type,omitempty"`
}

type BatchDNSRequest struct {
	Deletes  []BatchDNSDelete  `json:"deletes,omitempty"`
	Creates  []BatchDNSCreate  `json:"creates,omitempty"`
	Replaces []BatchDNSReplace `json:"replaces,omitempty"`
	Updates  []BatchDNSUpdate  `json:"updates,omitempty"`
}

type ResponseDnsRecordsBatchesResult struct {
	Deletes  []DomainDNSRecord `json:"deletes,omitempty"`
	Creates  []DomainDNSRecord `json:"creates,omitempty"`
	Replaces []DomainDNSRecord `json:"replaces,omitempty"`
	Updates  []DomainDNSRecord `json:"updates,omitempty"`
}

type DomainRecordListPayload struct {
	Pagination  PaginationMeta    `json:"pagination,omitempty"`
	Items       []DomainDNSRecord `json:"items,omitempty"`
	SearchQuery string            `json:"search_query,omitempty"`
}

type DomainRecordListResponse struct {
	Meta    ResponseMeta            `json:"meta,omitempty"`
	Payload DomainRecordListPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus       `json:"status,omitempty"`
}

type DomainRecordListAllResponse struct {
	Meta    ResponseMeta            `json:"meta,omitempty"`
	Payload DomainRecordListPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus       `json:"status,omitempty"`
}

type DomainRecordBatchPayload struct {
	Batch ResponseDnsRecordsBatchesResult `json:"batch,omitempty"`
}

type DomainRecordBatchResponse struct {
	Meta    ResponseMeta             `json:"meta,omitempty"`
	Payload DomainRecordBatchPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus        `json:"status,omitempty"`
}

type CDNStoragePathResponse struct {
	DomainName string `json:"domain_name,omitempty"`
	FullPath   string `json:"full_path,omitempty"`
	ID         string `json:"id,omitempty"`
	PathPrefix string `json:"path_prefix,omitempty"`
	StorageID  string `json:"storage_id,omitempty"`
	Subdomain  string `json:"subdomain,omitempty"`
	DomainID   string `json:"domain_id,omitempty"`
}

type RefreshedCDN struct {
	Address     string `json:"address,omitempty"`
	Name        string `json:"name,omitempty"`
	RefreshedAt string `json:"refreshed_at,omitempty"`
	Status      bool   `json:"status,omitempty"`
}

type CDNUserResponse struct {
	Password  *string `json:"password,omitempty"`
	SFTPHost  string  `json:"sftp_host,omitempty"`
	SFTPPort  int     `json:"sftp_port,omitempty"`
	StorageID string  `json:"storage_id,omitempty"`
	Username  string  `json:"username,omitempty"`
}

type CDNStorageResponse struct {
	BytesTotal       int                      `json:"bytes_total,omitempty"`
	CDNUser          *CDNUserResponse         `json:"cdn_user,omitempty"`
	DeletedAt        *string                  `json:"deleted_at,omitempty"`
	FilesCount       int                      `json:"files_count,omitempty"`
	ID               string                   `json:"id,omitempty"`
	LastFileChangeAt *string                  `json:"last_file_change_at,omitempty"`
	LastRefreshAt    *string                  `json:"last_refresh_at,omitempty"`
	Name             string                   `json:"name,omitempty"`
	NeedsRefresh     bool                     `json:"needs_refresh,omitempty"`
	Paths            []CDNStoragePathResponse `json:"paths,omitempty"`
	PurgeAt          *string                  `json:"purge_at,omitempty"`
	StartRefreshAt   *string                  `json:"start_refresh_at,omitempty"`
	SyncedDC         []RefreshedCDN           `json:"synced_dc,omitempty"`
}

type CDNStorageListPayload struct {
	Items      []CDNStorageResponse `json:"items,omitempty"`
	Pagination PaginationMeta       `json:"pagination,omitempty"`
}

type CDNStorageListResponse struct {
	Meta    ResponseMeta          `json:"meta,omitempty"`
	Payload CDNStorageListPayload `json:"payload,omitempty"`
	Status  ApiResponseStatus     `json:"status,omitempty"`
}

type CDNStoragePayload struct {
	Storage CDNStorageResponse `json:"storage,omitempty"`
}

type CDNStorageEnvelopeResponse struct {
	Meta    ResponseMeta      `json:"meta,omitempty"`
	Payload CDNStoragePayload `json:"payload,omitempty"`
	Status  ApiResponseStatus `json:"status,omitempty"`
}

type CDNUserPayload struct {
	User CDNUserResponse `json:"user,omitempty"`
}

type CDNUserEnvelopeResponse struct {
	Meta    ResponseMeta      `json:"meta,omitempty"`
	Payload CDNUserPayload    `json:"payload,omitempty"`
	Status  ApiResponseStatus `json:"status,omitempty"`
}

type CreateCDNStorageRequest struct {
	Name string `json:"name"`
}
type CreateCDNUserRequest struct {
	StorageID string `json:"storage_id"`
}
