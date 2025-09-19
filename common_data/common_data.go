package common_data

import (
	"encoding/json"
	"fmt"  // For Uri type
	"time" // For DateTime type
)

// ProblemDetails provides additional information in an error response.
type ProblemDetails struct {
	Type          *Uri           `json:"type,omitempty"`
	Title         string         `json:"title,omitempty"`
	Status        int32          `json:"status,omitempty"`
	Detail        string         `json:"detail,omitempty"`
	Instance      *Uri           `json:"instance,omitempty"`
	Cause         string         `json:"cause,omitempty"`
	InvalidParams []InvalidParam `json:"invalidParams,omitempty"`
	// Note: SupportedFeatures from common_data is not directly used here,
	// if it was, it would be *SupportedFeatures
}

// InvalidParam represents invalid parameters for ProblemDetails.
type InvalidParam struct {
	Param  string `json:"param"`
	Value  string `json:"value,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// Binary represents a string with format 'binary' as defined in OpenAPI.
type Binary string

// BinaryRm represents a string with format 'binary' as defined in OpenAPI with 'nullable: true' property.
type BinaryRm *Binary

// Bytes represents a string with format 'bytes' as defined in OpenAPI.
type Bytes string

// BytesRm represents a string with format 'bytes' as defined in OpenAPI with 'nullable: true' property.
type BytesRm *Bytes

// Date represents a string with format 'date' as defined in OpenAPI.
type Date string

// DateRm represents a string with format 'date' as defined in OpenAPI with 'nullable: true' property.
type DateRm *Date

// DateTime represents a string with format 'date-time' as defined in OpenAPI.
type DateTime time.Time

// UnmarshalJSON implements json.Unmarshaler for DateTime.
func (j *DateTime) UnmarshalJSON(b []byte) error {
	s := string(b)
	// Remove quotes
	if len(s) > 1 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return fmt.Errorf("invalid DateTime format: %s, error: %w", s, err)
	}
	*j = DateTime(t)
	return nil
}

// MarshalJSON implements json.Marshaler for DateTime.
func (j DateTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(j).Format(time.RFC3339))
}

// DateTimeRm represents a string with format 'date-time' as defined in OpenAPI with 'nullable:true' property.
type DateTimeRm *DateTime

// DiameterIdentity represents a Fully Qualified Domain Name.
type DiameterIdentity Fqdn

// DiameterIdentityRm represents a Fully Qualified Domain Name, but it also allows the null value.
type DiameterIdentityRm *FqdnRm

// Double represents a string with format 'double' as defined in OpenAPI.
type Double float64

// DoubleRm represents a string with format 'double' as defined in OpenAPI with 'nullable: true' property.
type DoubleRm *Double

// DurationSec indicates a time in seconds.
type DurationSec int32

// DurationSecRm indicates a time in seconds with OpenAPI defined 'nullable: true' property.
type DurationSecRm *DurationSec

// Float represents a string with format 'float' as defined in OpenAPI.
type Float float32

// FloatRm represents a string with format 'float' as defined in OpenAPI with the OpenAPI defined 'nullable: true' property.
type FloatRm *Float

// Int32 represents a string with format 'int32' as defined in OpenAPI.
type Int32 int32

// Int32Rm represents a string with format 'int32' as defined in OpenAPI with the OpenAPI defined 'nullable: true' property.
type Int32Rm *Int32

// Int64 represents a string with format 'int64' as defined in OpenAPI.
type Int64 int64

// Int64Rm represents a string with format 'int64' as defined in OpenAPI with the OpenAPI defined 'nullable: true' property.
type Int64Rm *Int64

// Ipv4Addr String identifying a IPv4 address formatted in the 'dotted decimal' notation as defined in RFC 1166.
type Ipv4Addr string

// Ipv4AddrRm String identifying a IPv4 address formatted in the 'dotted decimal' notation as defined in RFC 1166 with the OpenAPI defined 'nullable: true' property.
type Ipv4AddrRm *Ipv4Addr

// Ipv4AddrMask String identifying a IPv4 address mask formatted in the 'dotted decimal' notation as defined in RFC 1166.
type Ipv4AddrMask string

// Ipv4AddrMaskRm String identifying a IPv4 address mask formatted in the 'dotted decimal' notation as defined in RFC 1166 with the OpenAPI defined 'nullable: true' property.
type Ipv4AddrMaskRm *Ipv4AddrMask

// Ipv6Addr String identifying an IPv6 address formatted according to clause 4 of RFC5952.
type Ipv6Addr string

// Ipv6AddrRm String identifying an IPv6 address formatted according to clause 4 of RFC5952 with the OpenAPI 'nullable: true' property.
type Ipv6AddrRm *Ipv6Addr

// Ipv6Prefix String identifying an IPv6 address prefix formatted according to clause 4 of RFC 5952.
type Ipv6Prefix string

// Ipv6PrefixRm String identifying an IPv6 address prefix formatted according to clause 4 of RFC 5952 with the OpenAPI 'nullable: true' property.
type Ipv6PrefixRm *Ipv6Prefix

// MacAddr48 String identifying a MAC address formatted in the hexadecimal notation according to clause 1.1 and clause 2.1 of RFC 7042.
type MacAddr48 string

// MacAddr48Rm String identifying a MAC address formatted in the hexadecimal notation according to clause 1.1 and clause 2.1 of RFC 7042 with the OpenAPI 'nullable: true' property.
type MacAddr48Rm *MacAddr48

// SupportedFeatures indicates the features supported by an API.
type SupportedFeatures string

// Uinteger Unsigned Integer, i.e. only value 0 and integers above 0 are permissible.
type Uinteger uint64

// UintegerRm Unsigned Integer, i.e. only value 0 and integers above 0 are permissible with the OpenAPI 'nullable: true' property.
type UintegerRm *Uinteger

// Uint16 Integer where the allowed values correspond to the value range of an unsigned 16-bit integer.
type Uint16 uint16

// Uint16Rm Integer where the allowed values correspond to the value range of an unsigned 16-bit integer with the OpenAPI 'nullable: true' property.
type Uint16Rm *Uint16

// Uint32 Integer where the allowed values correspond to the value range of an unsigned 32-bit integer.
type Uint32 uint32

// Uint32Rm Integer where the allowed values correspond to the value range of an unsigned 32-bit integer with the OpenAPI 'nullable: true' property.
type Uint32Rm *Uint32

// Uint64 Integer where the allowed values correspond to the value range of an unsigned 64-bit integer.
type Uint64 uint64

// Uint64Rm Integer where the allowed values correspond to the value range of an unsigned 16-bit integer with the OpenAPI 'nullable: true' property.
type Uint64Rm *Uint64

// Uri String providing an URI formatted according to RFC 3986.
type Uri string

// UriRm String providing an URI formatted according to RFC 3986 with the OpenAPI 'nullable: true' property.
type UriRm *Uri

// VarUeId String represents the SUPI or GPSI.
type VarUeId string

// VarUeIdRm String represents the SUPI or GPSI with the OpenAPI 'nullable: true' property.
type VarUeIdRm *VarUeId

// TimeZone String with format "time-numoffset" optionally appended by "daylightSavingTime".
type TimeZone string

// TimeZoneRm String with format 'time-numoffset' optionally appended by '<daylightSavingTime>', but with the OpenAPI 'nullable: true' property.
type TimeZoneRm *TimeZone

// StnSr String representing the STN-SR as defined in clause 18.6 of 3GPP TS 23.003.
type StnSr string

// StnSrRm String representing the STN-SR as defined in clause 18.6 of 3GPP TS 23.003 with the OpenAPI 'nullable: true' property.
type StnSrRm *StnSr

// CMsisdn String representing the C-MSISDN as defined in clause 18.7 of 3GPP TS 23.003.
type CMsisdn string

// CMsisdnRm String representing the C-MSISDN as defined in clause 18.7 of 3GPP TS 23.003 with the OpenAPI 'nullable: true' property.
type CMsisdnRm *CMsisdn

// MonthOfYear integer between and including 1 and 12 denoting a month.
type MonthOfYear int32

// DayOfWeek integer between and including 1 and 7 denoting a weekday.
type DayOfWeek int32

// TimeOfDay String with format partial-time or full-time as defined in clause 5.6 of IETF RFC 3339.
type TimeOfDay string

// EmptyObject Empty JSON object { }.
type EmptyObject struct{}

// Fqdn Fully Qualified Domain Name.
type Fqdn string

// FqdnRm Fully Qualified Domain Name, but it also allows the null value.
type FqdnRm *Fqdn

// NullValue JSON's null value. This type is generally not needed directly in Go,
// as `nil` for pointers or `interface{}` handles nulls.
type NullValue string // Should be "null"

// NfInstanceId is a type for NF Instance Id.
type NfInstanceId string

// Supi is a type for Subscription Permanent Identifier.
type Supi string

// Snssai represents a Single Network Slice Selection Assistance Information.
type Snssai struct {
	Sst int32  `json:"sst"`
	Sd  string `json:"sd,omitempty"`
}

// SmallDataRateStatus represents the status of Small Data Rate.
type SmallDataRateStatus struct {
	RemainingAllowedPktNum int32  `json:"remainingAllowedPktNum"`
	ValidityTime           string `json:"validityTime,omitempty"` // Assuming this is a time string
}

// ApnRateStatus represents the status of APN rate.
type ApnRateStatus struct {
	RemainingAllowedPktNum int32  `json:"remainingAllowedPktNum"`
	ValidityTime           string `json:"validityTime,omitempty"` // Assuming this is a time string
}

// RefToBinaryData represents a reference to binary data.
type RefToBinaryData struct {
	ContentId string `json:"contentId"`
}

// The following types are referenced from TS29503_Nudm_UECM.yaml and are included here as placeholders.
// You will need to define their actual structures based on that OpenAPI file if they become relevant.

// SmsfRegistration is a placeholder for the schema defined in TS29503_Nudm_UECM.yaml.
type SmsfRegistration struct {
	// Add actual fields from TS29503_Nudm_UECM.yaml
	SmsfId *NfInstanceId `json:"smsfId,omitempty"` // Example field, using common_data.NfInstanceId
}

// IpSmGwGuidance is a placeholder for the schema defined in TS29503_Nudm_UECM.yaml.
type IpSmGwGuidance struct {
	// Add actual fields from TS29503_Nudm_UECM.yaml
	EasPort int32 `json:"easPort,omitempty"` // Example field
}

// PatchOperation Operations as defined in IETF RFC 6902.
type PatchOperation string

const (
	PatchOperationAdd     PatchOperation = "add"
	PatchOperationCopy    PatchOperation = "copy"
	PatchOperationMove    PatchOperation = "move"
	PatchOperationRemove  PatchOperation = "remove"
	PatchOperationReplace PatchOperation = "replace"
	PatchOperationTest    PatchOperation = "test"
)

// UriScheme HTTP and HTTPS URI scheme.
type UriScheme string

const (
	UriSchemeHttp  UriScheme = "http"
	UriSchemeHttps UriScheme = "https"
)

// ChangeType Indicates the type of change to be performed.
type ChangeType string

const (
	ChangeTypeAdd     ChangeType = "ADD"
	ChangeTypeMove    ChangeType = "MOVE"
	ChangeTypeRemove  ChangeType = "REMOVE"
	ChangeTypeReplace ChangeType = "REPLACE"
)

// HttpMethod HTTP methods.
type HttpMethod string

const (
	HttpMethodGet     HttpMethod = "GET"
	HttpMethodPost    HttpMethod = "POST"
	HttpMethodPut     HttpMethod = "PUT"
	HttpMethodDelete  HttpMethod = "DELETE"
	HttpMethodPatch   HttpMethod = "PATCH"
	HttpMethodOptions HttpMethod = "OPTIONS"
	HttpMethodHead    HttpMethod = "HEAD"
	HttpMethodConnect HttpMethod = "CONNECT"
	HttpMethodTrace   HttpMethod = "TRACE"
)

// MatchingOperator describes the supported matching operators.
type MatchingOperator string

const (
	MatchingOperatorFullMatch    MatchingOperator = "FULL_MATCH"
	MatchingOperatorMatchAll     MatchingOperator = "MATCH_ALL"
	MatchingOperatorStartsWith   MatchingOperator = "STARTS_WITH"
	MatchingOperatorNotStartWith MatchingOperator = "NOT_START_WITH"
	MatchingOperatorEndsWith     MatchingOperator = "ENDS_WITH"
	MatchingOperatorNotEndWith   MatchingOperator = "NOT_END_WITH"
	MatchingOperatorContains     MatchingOperator = "CONTAINS"
	MatchingOperatorNotContain   MatchingOperator = "NOT_CONTAIN"
)

// PlmnId represents the Permanent Land Mobile Network Identifier.
type PlmnId struct {
	Mcc string `json:"mcc"` // Mobile Country Code
	Mnc string `json:"mnc"` // Mobile Network Code
}

// PlmnIdNid represents the serving core network identity.
type PlmnIdNid struct {
	Mcc string `json:"mcc"` // Mobile Country Code
	Mnc string `json:"mnc"` // Mobile Network Code
	Nid string `json:"nid"` // Network Identifier
}

// PlmnIdNidRm represents the serving core network identity with a nullable property.
type PlmnIdNidRm *PlmnIdNid

// Tai represents the Tracking Area Identity.
type Tai struct {
	PlmnId PlmnId `json:"plmnId"`         // Permanent Land Mobile Network Identifier
	Tac    string `json:"tac"`            // Tracking Area Code
	Dcnr   bool   `json:"dcnr,omitempty"` // DCNR (Dual Connectivity with New Radio) supported indication
	Nid    string `json:"nid,omitempty"`  // Network Identifier
}

// TaiRm represents the Tracking Area Identity with a nullable property.
type TaiRm *Tai

// Ncgi represents the NR Cell Global Identifier.
type Ncgi struct {
	PlmnId   PlmnId `json:"plmnId"`   // Permanent Land Mobile Network Identifier
	NrCellId string `json:"nrCellId"` // NR Cell Identity
}

// NcgiRm represents the NR Cell Global Identifier with a nullable property.
type NcgiRm *Ncgi

// GlobalRanNodeId represents the Global RAN Node Identifier.
type GlobalRanNodeId struct {
	PlmnId    PlmnId `json:"plmnId"`              // Permanent Land Mobile Network Identifier
	NfId      string `json:"nfId,omitempty"`      // NF Instance Identifier
	RanNodeId string `json:"ranNodeId,omitempty"` // RAN Node Identifier
}

// GlobalRanNodeIdRm represents the Global RAN Node Identifier with a nullable property.
type GlobalRanNodeIdRm *GlobalRanNodeId

// SnssaiRm represents a Single Network Slice Selection Assistance Information with a nullable property.
type SnssaiRm *Snssai

// AuthStatus indicates the result of an authentication procedure.
type AuthStatus string

const (
	AuthStatusSuccess AuthStatus = "SUCCESS"
	AuthStatusFailure AuthStatus = "FAILURE"
)

// SponsorInformation Represents a sponsor information.
type SponsorInformation struct {
	SponsorId string `json:"sponsorId"` // It indicates Sponsor ID.
	AspId     string `json:"aspId"`     // It indicates Application Service Provider ID.
}

// UsageThreshold Represents a usage threshold.
type UsageThreshold struct {
	Duration       *DurationSec `json:"duration,omitempty"`
	TotalVolume    *Volume      `json:"totalVolume,omitempty"`
	DownlinkVolume *Volume      `json:"downlinkVolume,omitempty"`
	UplinkVolume   *Volume      `json:"uplinkVolume,omitempty"`
}

// UsageThresholdRm Represents the same as the UsageThreshold data type but with the nullable:true property.
type UsageThresholdRm *UsageThreshold

// TimeWindow Represents a time window identified by a start time and a stop time.
type TimeWindow struct {
	StartTime DateTime `json:"startTime"`
	StopTime  DateTime `json:"stopTime"`
}

// Acknowledgement Represents a successful acknowledgement of a notification.
type Acknowledgement struct {
	Details string `json:"details"` // A human-readable explanation specific to this successful acknowledgement
}

// LocationArea5G represents a geographical or service area within a 5G network.
type LocationArea5G struct {
	EutraCellIdList     []EutraCellId     `json:"eutraCellIdList,omitempty"`
	NcgiList            []Ncgi            `json:"ncgiList,omitempty"`
	GlobalRanNodeIdList []GlobalRanNodeId `json:"globalRanNodeIdList,omitempty"`
}

// EutraCellId String identifying a EUTRAN Cell Identity (ECAID) as defined in 3GPP TS 23.003, clause 9.3.1.
type EutraCellId string

// Volume Represents a volume.
type Volume int64

// VolumeRm Represents a volume with a nullable property.
type VolumeRm *Volume

// ResourceId String chosen by the 5GMS AF to serve as an identifier in a resource URI.
type ResourceId string

// Percentage indicates a percentage value.
type Percentage float64

// SdfMethod describes the SDF (Service Data Flow) method.
type SdfMethod string

const (
	SdfMethod5Tuple               SdfMethod = "5_TUPLE"
	SdfMethod2Tuple               SdfMethod = "2_TUPLE"
	SdfMethodTypeOfServiceMarking SdfMethod = "TYPE_OF_SERVICE_MARKING"
	SdfMethodFlowLabel            SdfMethod = "FLOW_LABEL"
	SdfMethodDomainName           SdfMethod = "DOMAIN_NAME"
)

// ProvisioningSessionType indicates the direction of the provisioning session.
type ProvisioningSessionType string

const (
	ProvisioningSessionTypeDownlink ProvisioningSessionType = "DOWNLINK"
	ProvisioningSessionTypeUplink   ProvisioningSessionType = "UPLINK"
)

// CacheStatus indicates the cache status.
type CacheStatus string

const (
	CacheStatusHit     CacheStatus = "HIT"
	CacheStatusMiss    CacheStatus = "MISS"
	CacheStatusExpired CacheStatus = "EXPIRED"
)

// EASRelocationTolerance indicates the tolerance for EAS relocation.
type EASRelocationTolerance string

const (
	EASRelocationToleranceRelocationUnaware    EASRelocationTolerance = "RELOCATION_UNAWARE"
	EASRelocationToleranceRelocationTolerant   EASRelocationTolerance = "RELOCATION_TOLERANT"
	EASRelocationToleranceRelocationIntolerant EASRelocationTolerance = "RELOCATION_INTOLERANT"
)

// DataSamplingRule Instructions on how UE data is to be sampled by the data collection client.
type DataSamplingRule struct {
	SamplingPeriod *Float          `json:"samplingPeriod,omitempty"`
	LocationFilter *LocationArea5G `json:"locationFilter,omitempty"`
}

// DataReportingRule Instructions on how collected UE data is to be reported by the data collection client to the Data Collection AF.
type DataReportingRule struct {
	ReportingProbability  *Percentage `json:"reportingProbability,omitempty"`
	ReportingFormat       *Uri        `json:"reportingFormat"`
	DataPackagingStrategy string      `json:"dataPackagingStrategy,omitempty"`
}

// DataCollectionClientType Indicating a type of data collection client that reports UE data to the Data Collection AF.
type DataCollectionClientType string

const (
	DataCollectionClientTypeDirect            DataCollectionClientType = "DIRECT"
	DataCollectionClientTypeIndirect          DataCollectionClientType = "INDIRECT"
	DataCollectionClientTypeApplicationServer DataCollectionClientType = "APPLICATION_SERVER"
)

type Dnn string

// DnnRm represents a nullable Data Network Name
type DnnRm *Dnn

// IpAddr represents an IP address (either IPv4 or IPv6)
type IpAddr struct {
	Ipv4Addr   *Ipv4Addr   `json:"ipv4Addr,omitempty"`
	Ipv6Addr   *Ipv6Addr   `json:"ipv6Addr,omitempty"`
	Ipv6Prefix *Ipv6Prefix `json:"ipv6Prefix,omitempty"`
}

// IpAddrRm represents a nullable IP address
type IpAddrRm *IpAddr

// WebsockNotifConfig represents WebSocket notification configuration
type WebsockNotifConfig struct {
	WebsocketUri        string `json:"websocketUri"`
	RequestWebsocketUri bool   `json:"requestWebsocketUri,omitempty"`
	WebsocketLocalPort  int32  `json:"websocketLocalPort,omitempty"`
}

// GroupId represents a group identifier
type GroupId string

// GroupIdRm represents a nullable group identifier
type GroupIdRm *GroupId

// ApplicationId represents an application identifier
type ApplicationId string

// ApplicationIdRm represents a nullable application identifier
type ApplicationIdRm *ApplicationId

// Dnai represents a Data Network Access Identifier
type Dnai string

// DnaiRm represents a nullable Data Network Access Identifier
type DnaiRm *Dnai

// UserLocation represents user location information
type UserLocation struct {
	EutraLocation *EutraLocation `json:"eutraLocation,omitempty"`
	NrLocation    *NrLocation    `json:"nrLocation,omitempty"`
	N3gaLocation  *N3gaLocation  `json:"n3gaLocation,omitempty"`
	UtraLocation  *UtraLocation  `json:"utraLocation,omitempty"`
	GeraLocation  *GeraLocation  `json:"geraLocation,omitempty"`
}

// DdnFailureSubscription represents DDN failure subscription information
type DdnFailureSubscription struct {
	NotificationUri   string `json:"notificationUri"`
	SupportedFeatures string `json:"supportedFeatures,omitempty"`
	DnaiList          []Dnai `json:"dnaiList,omitempty"`
	SubscriptionId    string `json:"subscriptionId,omitempty"`
}

// IpFlowDescription represents IP flow description
type IpFlowDescription struct {
	IpTrafficFilter   *IpTrafficFilter `json:"ipTrafficFilter,omitempty"`
	PacketFilterUsage bool             `json:"packetFilterUsage,omitempty"`
	PacketFilterSet   *PacketFilterSet `json:"packetFilterSet,omitempty"`
}

// PacketFilterSet represents a packet filter set
type PacketFilterSet struct {
	PacketFilterList []PacketFilter `json:"packetFilterList"`
}

// PacketFilter represents a packet filter
type PacketFilter struct {
	Direction     string `json:"direction"`
	Identifier    int32  `json:"identifier"`
	Protocol      int32  `json:"protocol,omitempty"`
	LocalPort     string `json:"localPort,omitempty"`
	RemotePort    string `json:"remotePort,omitempty"`
	LocalAddress  string `json:"localAddress,omitempty"`
	RemoteAddress string `json:"remoteAddress,omitempty"`
}

// EllipsoidArc represents an ellipsoid arc
type EllipsoidArc struct {
	Point       *Point  `json:"point"`
	InnerRadius float32 `json:"innerRadius"`
	OuterRadius float32 `json:"outerRadius"`
	StartAngle  float32 `json:"startAngle"`
	EndAngle    float32 `json:"endAngle"`
}

// PduSessionType represents PDU session type
type PduSessionType string

const (
	PduSessionTypeIPv4         PduSessionType = "IPV4"
	PduSessionTypeIPv6         PduSessionType = "IPV6"
	PduSessionTypeIPv4v6       PduSessionType = "IPV4V6"
	PduSessionTypeUnstructured PduSessionType = "UNSTRUCTURED"
	PduSessionTypeEthernet     PduSessionType = "ETHERNET"
)

// IpIndex represents IP index
type IpIndex int32

// NfGroupId represents NF Group identifier
type NfGroupId string

// N1MessageClass represents N1 message class
type N1MessageClass string

const (
	N1MessageClass5GMM N1MessageClass = "5GMM"
	N1MessageClassSM   N1MessageClass = "SM"
	N1MessageClassLPP  N1MessageClass = "LPP"
)

// N2InformationClass represents N2 information class
type N2InformationClass string

const (
	N2InformationClassSM    N2InformationClass = "SM"
	N2InformationClassNRPPa N2InformationClass = "NRPPa"
)

// NfServiceSetId represents NF Service Set identifier
type NfServiceSetId string

// NfSetId represents NF Set identifier
type NfSetId string

// AfEvent represents AF event
type AfEvent string

const (
	AfEventAccessTypeChange        AfEvent = "ACCESS_TYPE_CHANGE"
	AfEventPlmnChange              AfEvent = "PLMN_CHANGE"
	AfEventConnectivityStateChange AfEvent = "CONNECTIVITY_STATE_CHANGE"
	AfEventUeLocationChange        AfEvent = "UE_LOCATION_CHANGE"
)

// ChangeItem represents a change item
type ChangeItem struct {
	Op        string      `json:"op"`
	Path      string      `json:"path"`
	From      string      `json:"from,omitempty"`
	OrigValue interface{} `json:"origValue,omitempty"`
	NewValue  interface{} `json:"newValue,omitempty"`
}

// AmfName represents AMF name
type AmfName string

// Nid represents Network identifier
type Nid string

// ExtSnssai represents extended S-NSSAI
type ExtSnssai struct {
	Sst        int32     `json:"sst"`
	Sd         string    `json:"sd,omitempty"`
	SdRanges   []SdRange `json:"sdRanges,omitempty"`
	WildcardSd bool      `json:"wildcardSd,omitempty"`
}

// SdRange represents S-NSSAI SD range
type SdRange struct {
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"`
}

// NwdafEvent represents NWDAF event
type NwdafEvent string

const (
	NwdafEventSliceLoadLevel     NwdafEvent = "SLICE_LOAD_LEVEL"
	NwdafEventNetworkPerformance NwdafEvent = "NETWORK_PERFORMANCE"
	NwdafEventQosSustainability  NwdafEvent = "QOS_SUSTAINABILITY"
)

// ExternalClientType represents external client type
type ExternalClientType string

const (
	ExternalClientTypeEmergencyServices  ExternalClientType = "EMERGENCY_SERVICES"
	ExternalClientTypeValueAddedServices ExternalClientType = "VALUE_ADDED_SERVICES"
)

// LMFIdentification represents LMF identification
type LMFIdentification string

// RatType represents RAT type
type RatType string

const (
	RatTypeNR      RatType = "NR"
	RatTypeEUTRA   RatType = "EUTRA"
	RatTypeWLAN    RatType = "WLAN"
	RatTypeVIRTUAL RatType = "VIRTUAL"
)

// AccessType represents access type
type AccessType string

const (
	AccessType3GPPAccess    AccessType = "3GPP_ACCESS"
	AccessTypeNon3GPPAccess AccessType = "NON_3GPP_ACCESS"
)

// SupportedGADShapes represents supported GAD shapes
type SupportedGADShapes string

const (
	SupportedGADShapesPoint            SupportedGADShapes = "POINT"
	SupportedGADShapesPointUncertainty SupportedGADShapes = "POINT_UNCERTAINTY"
	SupportedGADShapesEllipsoidArc     SupportedGADShapes = "ELLIPSOID_ARC"
)

// NetworkNodeDiameterAddress represents network node diameter address
type NetworkNodeDiameterAddress struct {
	Name  string `json:"name"`
	Realm string `json:"realm"`
}

// N32Purpose represents N32 purpose
type N32Purpose string

const (
	N32PurposeRoaming   N32Purpose = "ROAMING"
	N32PurposeInterPLMN N32Purpose = "INTER_PLMN"
)

// LinksValueSchema represents links value schema
type LinksValueSchema struct {
	Href string `json:"href,omitempty"`
}

// NsacSai represents NSAC SAI
type NsacSai struct {
	PlmnId PlmnId   `json:"plmnId"`
	Tac    string   `json:"tac"`
	Nssai  []Snssai `json:"nssai"`
}

// MbsSessionId represents MBS session identifier
type MbsSessionId string

// MbsServiceAreaInfo represents MBS service area information
type MbsServiceAreaInfo struct {
	MbsServiceArea []Tai `json:"mbsServiceArea,omitempty"`
}

// Pei represents Permanent Equipment Identifier
type Pei string

// PeiRm represents nullable Permanent Equipment Identifier
type PeiRm *Pei

// EutraLocation represents E-UTRA location information
type EutraLocation struct {
	Tai                      Tai   `json:"tai"`
	Ecgi                     Ecgi  `json:"ecgi"`
	AgeOfLocationInformation int32 `json:"ageOfLocationInformation,omitempty"`
}

// NrLocation represents NR location information
type NrLocation struct {
	Tai                      Tai   `json:"tai"`
	Ncgi                     Ncgi  `json:"ncgi"`
	AgeOfLocationInformation int32 `json:"ageOfLocationInformation,omitempty"`
}

// N3gaLocation represents N3GA location information
type N3gaLocation struct {
	N3gppTai   Tai      `json:"n3gppTai,omitempty"`
	N3IwfId    string   `json:"n3IwfId,omitempty"`
	UeIpv4Addr Ipv4Addr `json:"ueIpv4Addr,omitempty"`
	UeIpv6Addr Ipv6Addr `json:"ueIpv6Addr,omitempty"`
	PortNumber int32    `json:"portNumber,omitempty"`
}

// UtraLocation represents UTRA location information
type UtraLocation struct {
	Tai        Tai    `json:"tai"`
	UtraCellId string `json:"utraCellId"`
}

// GeraLocation represents GERAN location information
type GeraLocation struct {
	Tai         Tai    `json:"tai"`
	GeranCellId string `json:"geranCellId"`
}

// TrafficRoute represents a traffic route
type TrafficRoute struct {
	Ipv4Addr   *Ipv4Addr  `json:"ipv4Addr,omitempty"`
	Ipv6Addr   *Ipv6Addr  `json:"ipv6Addr,omitempty"`
	PortNumber *int32     `json:"portNumber,omitempty"`
	Uri        *Uri       `json:"uri,omitempty"`
	MacAddr48  *MacAddr48 `json:"macAddr48,omitempty"`
	Dnai       *Dnai      `json:"dnai,omitempty"`
}

// ServiceArea represents a service area
type ServiceArea struct {
	PlmnId       *PlmnId         `json:"plmnId,omitempty"`
	LocationArea *LocationArea5G `json:"locationArea,omitempty"`
}

// AmfSetId represents an AMF Set ID
type AmfSetId string

// AmfRegionId represents an AMF Region ID
type AmfRegionId string

// Guami represents a Globally Unique AMF ID
type Guami struct {
	PlmnId      PlmnId       `json:"plmnId"`
	AmfId       string       `json:"amfId"`
	AmfSetId    *AmfSetId    `json:"amfSetId,omitempty"`
	AmfRegionId *AmfRegionId `json:"amfRegionId,omitempty"`
}

// EventType represents an event type
type EventType string

const (
	EventTypeLocationReport           EventType = "LOCATION_REPORT"
	EventTypePresenceInAreaOfInterest EventType = "PRESENCE_IN_AREA_OF_INTEREST"
	EventTypeUeCommunication          EventType = "UE_COMMUNICATION"
	EventTypeUeMobility               EventType = "UE_MOBILITY"
)

// AtsssCapability represents ATSSS capability
type AtsssCapability struct {
	AtsssLL       bool `json:"atsssLL,omitempty"`
	Mptcp         bool `json:"mptcp,omitempty"`
	RttWithoutPmf bool `json:"rttWithoutPmf,omitempty"`
}

// CallbackUriPrefixItem represents a callback URI prefix item
type CallbackUriPrefixItem struct {
	UriPrefix   string `json:"uriPrefix"`
	PrefixMatch bool   `json:"prefixMatch,omitempty"`
}

// Link represents a link
type Link struct {
	Href string `json:"href,omitempty"`
}

// DurationSecRo represents DurationSec with read-only property
type DurationSecRo DurationSec

// Gpsi represents a Generic Public Subscription Identifier
type Gpsi string

// GpsiRm represents a nullable Generic Public Subscription Identifier
type GpsiRm *Gpsi

// ExternalGroupId represents an External Group Identifier
type ExternalGroupId string

// ExternalGroupIdRm represents a nullable External Group Identifier
type ExternalGroupIdRm *ExternalGroupId

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeN1_MESSAGE        NotificationType = "N1_MESSAGE"
	NotificationTypeN2_INFORMATION    NotificationType = "N2_INFORMATION"
	NotificationTypeDATA_REPORT       NotificationType = "DATA_REPORT"
	NotificationTypeEVENT_TRIGGERED   NotificationType = "EVENT_TRIGGERED"
	NotificationTypePERIODIC          NotificationType = "PERIODIC"
	NotificationTypeTHRESHOLD_REACHED NotificationType = "THRESHOLD_REACHED"
	NotificationTypeCONDITION_MET     NotificationType = "CONDITION_MET"
)

// Condition represents a monitoring condition
type Condition struct {
	ConditionType       ConditionNotificationType `json:"conditionType"`
	ThresholdValue      *float64                  `json:"thresholdValue,omitempty"`
	TriggeringCondition string                    `json:"triggeringCondition,omitempty"`
	ReportingInterval   *DurationSec              `json:"reportingInterval,omitempty"`
	EventThreshold      *int32                    `json:"eventThreshold,omitempty"`
}

// GroupReportCondition represents a group of conditions for reporting
type GroupReportCondition struct {
	GroupId           string                `json:"groupId,omitempty"`
	Conditions        []Condition           `json:"conditions"`
	NotificationMode  EventNotificationMode `json:"notificationMode,omitempty"`
	NotificationTypes []NotificationType    `json:"notificationTypes,omitempty"`
	ReportingInterval *DurationSec          `json:"reportingInterval,omitempty"`
	EventThreshold    *int32                `json:"eventThreshold,omitempty"`
	SupportedFeatures string                `json:"supportedFeatures,omitempty"`
}

// EventNotificationMode represents the mode for event notification
type EventNotificationMode string

const (
	EventNotificationModeDirect   EventNotificationMode = "DIRECT"
	EventNotificationModeDeferred EventNotificationMode = "DEFERRED"
	EventNotificationModeBoth     EventNotificationMode = "BOTH"
	EventNotificationModeNone     EventNotificationMode = "NONE"
)

// ConditionNotificationType represents the type of condition notification
type ConditionNotificationType string

const (
	ConditionNotificationTypeTriggered  ConditionNotificationType = "TRIGGERED"
	ConditionNotificationTypePeriodic   ConditionNotificationType = "PERIODIC"
	ConditionNotificationTypeThreshold  ConditionNotificationType = "THRESHOLD"
	ConditionNotificationTypeEventBased ConditionNotificationType = "EVENT_BASED"
)

// ConditionGroupReport represents a condition group report
type ConditionGroupReport struct {
	ConditionType       ConditionNotificationType `json:"conditionType"`
	NotificationMode    EventNotificationMode     `json:"notificationMode,omitempty"`
	ThresholdValue      *float64                  `json:"thresholdValue,omitempty"`
	TriggeringCondition string                    `json:"triggeringCondition,omitempty"`
	ReportingInterval   *DurationSec              `json:"reportingInterval,omitempty"`
	EventThreshold      *int32                    `json:"eventThreshold,omitempty"`
}

// ReportingInformation from TS29523_Npcf_EventExposure.yaml
type ReportingInformation struct {
	RepPeriod       *int32                 `json:"repPeriod,omitempty"`
	EvoNotifMethod  *EventNotificationMode `json:"evoNotifMethod,omitempty"`
	MaxReportNbr    *int32                 `json:"maxReportNbr,omitempty"`
	MonDur          *DateTime              `json:"monDur,omitempty"` // Using common_data.DateTime for date-time format
	SamplePer       *int32                 `json:"samplePer,omitempty"`
	Conds           *Condition             `json:"conds,omitempty"`
	RecurReports    *bool                  `json:"recurReports,omitempty"`
	GroupRepCond    *GroupReportCondition  `json:"groupRepCond,omitempty"`
	NotificationUri *Uri                   `json:"notificationUri,omitempty"`
	NotifType       *NotificationType      `json:"notifType,omitempty"`
	EventSubs       []string               `json:"eventSubs,omitempty"`
}
