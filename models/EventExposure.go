package models

import (
	"5g/common_data" // Adjust "your_module_path" to your actual module name
	"encoding/json"
	// For common_data.DateTime type
)

// NefEventExposureSubsc Represents an Individual Network Exposure Event Subscription resource.
type NefEventExposureSubsc struct {
	DataAccProfId  string                            `json:"dataAccProfId,omitempty"`
	EventsSubs     []NefEventSubs                    `json:"eventsSubs"`
	EventsRepInfo  *common_data.ReportingInformation `json:"eventsRepInfo,omitempty"`
	NotifUri       common_data.Uri                   `json:"notifUri"`
	NotifId        string                            `json:"notifId"`
	EventNotifs    []NefEventNotification            `json:"eventNotifs,omitempty"`
	SuppFeat       *common_data.SupportedFeatures    `json:"suppFeat,omitempty"`
	SubscriptionId string                            `json:"subscriptionId"`
}

// NefEventExposureNotif Represents notifications on network exposure event(s) that occurred for an Individual Network Exposure Event Subscription resource.
type NefEventExposureNotif struct {
	NotifId     string                 `json:"notifId"`
	EventNotifs []NefEventNotification `json:"eventNotifs"`
}

// NefEventNotification Represents information related to an event to be reported.
type NefEventNotification struct {
	Event                 NefEvent                                 `json:"event"`
	TimeStamp             common_data.DateTime                     `json:"timeStamp"`
	SvcExprcInfos         []ServiceExperienceInfo                  `json:"svcExprcInfos,omitempty"`
	UeMobilityInfos       []UeMobilityInfo                         `json:"ueMobilityInfos,omitempty"`
	UeCommInfos           []UeCommunicationInfo                    `json:"ueCommInfos,omitempty"`
	ExcepInfos            []ExceptionInfo                          `json:"excepInfos,omitempty"`
	CongestionInfos       []UserDataCongestionCollection           `json:"congestionInfos,omitempty"`
	PerfDataInfos         []PerformanceDataInfo                    `json:"perfDataInfos,omitempty"`
	DispersionInfos       []DispersionCollection                   `json:"dispersionInfos,omitempty"`
	CollBhvrInfs          []CollectiveBehaviourInfo                `json:"collBhvrInfs,omitempty"`
	MsQoeMetrInfos        []MsQoeMetricsCollection                 `json:"msQoeMetrInfos,omitempty"` // Deprecated
	MsQoeMetrics          []QoEMetricsCollection                   `json:"msQoeMetrics,omitempty"`
	MsConsumpInfos        []MsConsumptionCollection                `json:"msConsumpInfos,omitempty"` // Deprecated
	MsConsumpReports      []ConsumptionReportingUnitsCollection    `json:"msConsumpReports,omitempty"`
	MsNetAssInvInfos      []MsNetAssInvocationCollection           `json:"msNetAssInvInfos,omitempty"` // Deprecated
	MsNetAssistInvocation []NetworkAssistanceInvocationsCollection `json:"msNetAssistInvocation,omitempty"`
	MsDynPlyInvInfos      []MsDynPolicyInvocationCollection        `json:"msDynPlyInvInfos,omitempty"` // Deprecated
	MsDynPlyInvocation    []DynamicPolicyInvocationsCollection     `json:"msDynPlyInvocation,omitempty"`
	MsAccActInfos         []MSAccessActivityCollection             `json:"msAccActInfos,omitempty"` // Deprecated
	MsAccess              []MediaStreamingAccessesCollection       `json:"msAccess,omitempty"`
	GnssAssistDataInfo    *GNSSAssistDataInfo                      `json:"gnssAssistDataInfo,omitempty"`
	DatVolTransTimeInfos  []DatVolTransTimeCollection              `json:"datVolTransTimeInfos,omitempty"`
}

// NefEventSubs Represents an event to be subscribed and the related event filter information.
type NefEventSubs struct {
	Event        NefEvent                          `json:"event"`
	EventFilter  *NefEventFilter                   `json:"eventFilter,omitempty"`
	EventRepInfo *common_data.ReportingInformation `json:"eventRepInfo,omitempty"`
}

// NefEventFilter Represents event filter information for an event.
type NefEventFilter struct {
	TgtUe     *TargetUeIdentification     `json:"tgtUe"`
	AppIds    []common_data.ApplicationId `json:"appIds,omitempty"`
	LocArea   *NetworkAreaInfo            `json:"locArea,omitempty"`
	CollAttrs []CollectiveBehaviourFilter `json:"collAttrs,omitempty"`
}

// TargetUeIdentification Identifies the UE to which the request applies.
type TargetUeIdentification struct {
	Supis         []common_data.Supi    `json:"supis,omitempty"`
	InterGroupIds []common_data.GroupId `json:"interGroupIds,omitempty"`
	AnyUeId       bool                  `json:"anyUeId,omitempty"` // Default is false
	UeIpAddr      *common_data.IpAddr   `json:"ueIpAddr,omitempty"`
}

// ServiceExperienceInfo Contains service experience information associated with an application.
type ServiceExperienceInfo struct {
	AppId          *common_data.ApplicationId     `json:"appId,omitempty"`
	Supis          []common_data.Supi             `json:"supis,omitempty"`
	SvcExpPerFlows []ServiceExperienceInfoPerFlow `json:"svcExpPerFlows"`
	ContrWeights   []common_data.Uinteger         `json:"contrWeights,omitempty"`
}

// UeMobilityInfo Contains UE mobility information associated with an application. If the "appId" attribute is
// not present, then indicates the collected UE mobility information is applicable to all the
// applications for the UE.
type UeMobilityInfo struct {
	Supi    common_data.Supi           `json:"supi"`
	AppId   *common_data.ApplicationId `json:"appId,omitempty"`
	UeTrajs []UeTrajectoryInfo         `json:"ueTrajs"`
	Areas   []NetworkAreaInfo          `json:"areas,omitempty"`
}

// UeCommunicationInfo Contains UE communication information associated with an application.
type UeCommunicationInfo struct {
	Supi         common_data.Supi           `json:"supi,omitempty"`
	InterGroupId *common_data.GroupId       `json:"interGroupId,omitempty"`
	AppId        *common_data.ApplicationId `json:"appId,omitempty"`
	Comms        []CommunicationCollection  `json:"comms"`
}

// UeTrajectoryInfo Contains UE trajectory information.
type UeTrajectoryInfo struct {
	Ts       common_data.DateTime     `json:"ts"`
	Location common_data.UserLocation `json:"location"`
}

// PerformanceDataInfo Contains Performance Data Analytics related information collection.
type PerformanceDataInfo struct {
	AppId           *common_data.ApplicationId `json:"appId,omitempty"`
	UeIpAddr        *common_data.IpAddr        `json:"ueIpAddr,omitempty"`
	IpTrafficFilter *FlowInfo                  `json:"ipTrafficFilter,omitempty"`
	UserLoc         *common_data.UserLocation  `json:"userLoc,omitempty"`
	AppLocs         []common_data.Dnai         `json:"appLocs,omitempty"`
	AsAddr          *AddrFqdn                  `json:"asAddr,omitempty"`
	PerfData        *PerformanceData           `json:"perfData"`
	TimeStamp       common_data.DateTime       `json:"timeStamp"`
}

// GNSSAssistDataInfo Represents GNSS Assistance Data related information.
type GNSSAssistDataInfo struct {
	GnssAssistData GNSSAssistData           `json:"gnssAssistData"`
	ServArea       GNSSServArea             `json:"servArea"`
	SourceInfo     *GeographicalCoordinates `json:"sourceInfo,omitempty"`
}

// GNSSServArea Represents the serving area of the GNSS Assistance Data.
type GNSSServArea struct {
	GeographicalArea *GeographicArea   `json:"geographicalArea,omitempty"`
	TaiList          []common_data.Tai `json:"taiList,omitempty"`
	// oneOf: Either GeographicalArea or TaiList must be present
}

// NefEvent Represents a Network Exposure Event.
// Possible values are:
// - SVC_EXPERIENCE
// - UE_MOBILITY
// - UE_COMM
// - EXCEPTIONS
// - USER_DATA_CONGESTION
// - PERF_DATA
// - DISPERSION
// - COLLECTIVE_BEHAVIOUR
// - MS_QOE_METRICS
// - MS_CONSUMPTION
// - MS_NET_ASSIST_INVOCATION
// - MS_DYN_POLICY_INVOCATION
// - MS_ACCESS_ACTIVITY
// - GNSS_ASSISTANCE_DATA
// - DATA_VOLUME_TRANSFER_TIME
type NefEvent string

const (
	NefEventSvcExperience          NefEvent = "SVC_EXPERIENCE"
	NefEventUeMobility             NefEvent = "UE_MOBILITY"
	NefEventUeComm                 NefEvent = "UE_COMM"
	NefEventExceptions             NefEvent = "EXCEPTIONS"
	NefEventUserDataCongestion     NefEvent = "USER_DATA_CONGESTION"
	NefEventPerfData               NefEvent = "PERF_DATA"
	NefEventDispersion             NefEvent = "DISPERSION"
	NefEventCollectiveBehaviour    NefEvent = "COLLECTIVE_BEHAVIOUR"
	NefEventMsQoeMetrics           NefEvent = "MS_QOE_METRICS"
	NefEventMsConsumption          NefEvent = "MS_CONSUMPTION"
	NefEventMsNetAssistInvocation  NefEvent = "MS_NET_ASSIST_INVOCATION"
	NefEventMsDynPolicyInvocation  NefEvent = "MS_DYN_POLICY_INVOCATION"
	NefEventMsAccessActivity       NefEvent = "MS_ACCESS_ACTIVITY"
	NefEventGnssAssistanceData     NefEvent = "GNSS_ASSISTANCE_DATA"
	NefEventDataVolumeTransferTime NefEvent = "DATA_VOLUME_TRANSFER_TIME"
)

// UnmarshalJSON implements json.Unmarshaler for NefEvent.
func (j *NefEvent) UnmarshalJSON(b []byte) error {
	var v string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch v {
	case "SVC_EXPERIENCE":
		*j = NefEventSvcExperience
	case "UE_MOBILITY":
		*j = NefEventUeMobility
	case "UE_COMM":
		*j = NefEventUeComm
	case "EXCEPTIONS":
		*j = NefEventExceptions
	case "USER_DATA_CONGESTION":
		*j = NefEventUserDataCongestion
	case "PERF_DATA":
		*j = NefEventPerfData
	case "DISPERSION":
		*j = NefEventDispersion
	case "COLLECTIVE_BEHAVIOUR":
		*j = NefEventCollectiveBehaviour
	case "MS_QOE_METRICS":
		*j = NefEventMsQoeMetrics
	case "MS_CONSUMPTION":
		*j = NefEventMsConsumption
	case "MS_NET_ASSIST_INVOCATION":
		*j = NefEventMsNetAssistInvocation
	case "MS_DYN_POLICY_INVOCATION":
		*j = NefEventMsDynPolicyInvocation
	case "MS_ACCESS_ACTIVITY":
		*j = NefEventMsAccessActivity
	case "GNSS_ASSISTANCE_DATA":
		*j = NefEventGnssAssistanceData
	case "DATA_VOLUME_TRANSFER_TIME":
		*j = NefEventDataVolumeTransferTime
	default:
		// Allows for future extensions to the enumeration
		*j = NefEvent(v)
	}
	return nil
}

// GNSSAssistData Represents GNSS Assistance Data encoded as specified in clause 6.5.2.1 of 3GPP TS 37.355 [31].
type GNSSAssistData string

// ExceptionInfo from TS29517_Naf_EventExposure.yaml
// Represents an exception event subscription filter or notification.
type ExceptionInfo struct {
	ExpId          string                              `json:"expId,omitempty"`
	ExpType        string                              `json:"expType,omitempty"` // e.g., "DDN_FAILURE"
	DdnFailureSubs *common_data.DdnFailureSubscription `json:"ddnFailureSubs,omitempty"`
	// Add other fields as per TS29517 ExceptionInfo schema
}

// UserDataCongestionCollection from TS29517_Naf_EventExposure.yaml
// Represents user data congestion information.
type UserDataCongestionCollection struct {
	CongestionLevel string              `json:"congestionLevel,omitempty"` // e.g., "HIGH", "MEDIUM", "LOW"
	UeIpAddr        *common_data.IpAddr `json:"ueIpAddr,omitempty"`
	// Add other fields as per TS29517 UserDataCongestionCollection schema
}

// DispersionCollection from TS29517_Naf_EventExposure.yaml
// Represents dispersion information.
type DispersionCollection struct {
	Dispersion  string           `json:"dispersion,omitempty"`  // e.g., "HIGH", "LOW"
	TrafficType string           `json:"trafficType,omitempty"` // e.g., "UL", "DL"
	NetworkArea *NetworkAreaInfo `json:"networkArea,omitempty"`
	// Add other fields as per TS29517 DispersionCollection schema
}

// CollectiveBehaviourInfo from TS29517_Naf_EventExposure.yaml
// Represents collective behaviour information.
type CollectiveBehaviourInfo struct {
	CollBhvId string `json:"collBhvId,omitempty"`
	Behavior  string `json:"behavior,omitempty"` // e.g., "NORMAL", "ABNORMAL"
	// Add other fields as per TS29517 CollectiveBehaviourInfo schema
}

// MsQoeMetricsCollection from TS29517_Naf_EventExposure.yaml
// Represents a collection of Media Streaming QoE Metrics (deprecated).
type MsQoeMetricsCollection struct {
	QoeMetric string `json:"qoeMetric,omitempty"`
	// Add other fields as per TS29517 MsQoeMetricsCollection schema
}

// ConsumptionReportingUnitsCollection from TS26512_EventExposure.yaml
// A collection of Media Streaming Consumption Reporting Units.
type ConsumptionReportingUnitsCollection struct {
	// This would likely have fields related to consumption reports.
	// Example: BytesConsumed int64 `json:"bytesConsumed,omitempty"`
	// This often references `TS26512_CommonData.yaml#/components/schemas/ConsumptionReport`
	// For now, it's a placeholder struct.
	Unit string `json:"unit,omitempty"` // Placeholder field
}

// QoEMetricsCollection from TS26512_EventExposure.yaml
// A collection of Media Streaming QoE Metrics.
type QoEMetricsCollection struct {
	// This would typically contain an array of actual QoE metric records.
	// Example: Records []QoeMetricRecord `json:"records"`
	Metrics string `json:"metrics,omitempty"` // Placeholder field
}

// MsConsumptionCollection from TS29517_Naf_EventExposure.yaml (deprecated)
// Represents a collection of Media Streaming Consumption information.
type MsConsumptionCollection struct {
	ConsumedBytes int32 `json:"consumedBytes,omitempty"`
	// Add other fields as per TS29517 MsConsumptionCollection schema
}

// MsNetAssInvocationCollection from TS29517_Naf_EventExposure.yaml (deprecated)
// Represents a collection of Media Streaming Network Assistance Invocation information.
type MsNetAssInvocationCollection struct {
	InvocationType string `json:"invocationType,omitempty"`
	// Add other fields as per TS29517 MsNetAssInvocationCollection schema
}

// NetworkAssistanceInvocationsCollection from TS26512_EventExposure.yaml
// A collection of Media Streaming Network Assistance Invocations.
type NetworkAssistanceInvocationsCollection struct {
	// Example: Invocations []NetworkAssistanceInvocation `json:"invocations"`
	InvocationType string `json:"invocationType,omitempty"` // Placeholder field
}

// MsDynPolicyInvocationCollection from TS29517_Naf_EventExposure.yaml (deprecated)
// Represents a collection of Media Streaming Dynamic Policy Invocation information.
type MsDynPolicyInvocationCollection struct {
	PolicyAction string `json:"policyAction,omitempty"`
	// Add other fields as per TS29517 MsDynPolicyInvocationCollection schema
}

// DynamicPolicyInvocationsCollection from TS26512_EventExposure.yaml
// A collection of Media Streaming Dynamic Policy Invocations.
type DynamicPolicyInvocationsCollection struct {
	// Example: Invocations []DynamicPolicyInvocation `json:"invocations"`
	PolicyAction string `json:"policyAction,omitempty"` // Placeholder field
}

// MSAccessActivityCollection from TS29517_Naf_EventExposure.yaml (deprecated)
// Represents a collection of Media Streaming Access Activity information.
type MSAccessActivityCollection struct {
	AccessType string `json:"accessType,omitempty"`
	// Add other fields as per TS29517 MSAccessActivityCollection schema
}

// MediaStreamingAccessesCollection from TS26512_EventExposure.yaml
// A collection of Media Streaming Access Event records.
type MediaStreamingAccessesCollection struct {
	BaseEventCollection
	Records []MediaStreamingAccessEvent `json:"records"`
}

// MediaStreamingAccessEvent from TS26512_EventExposure.yaml
// A Media Streaming Access Event record.
type MediaStreamingAccessEvent struct {
	BaseEventRecord
	// MediaStreamingAccess (from TS26512_CommonData.yaml#/components/schemas/MediaStreamingAccess)
	// Example: AccessType string `json:"accessType,omitempty"`
	// Placeholder for the referenced schema
	MediaStreamingAccess string `json:"mediaStreamingAccess,omitempty"` // Placeholder for the actual struct
}

// DatVolTransTimeCollection from TS29517_Naf_EventExposure.yaml
// Represents data volume transfer time collection.
type DatVolTransTimeCollection struct {
	AvgTransferTime int32 `json:"avgTransferTime,omitempty"`
	// Add other fields as per TS29517 DatVolTransTimeCollection schema
}

// NetworkAreaInfo from TS29554_Npcf_BDTPolicyControl.yaml
// Represents a network area information in a geographical area or a list of Tracking Areas or a list of
// E-UTRA Cell Identities or a list of NR Cell Identities or a list of NG RAN nodes.
type NetworkAreaInfo struct {
	Ecgis       []common_data.Ecgi            `json:"ecgis,omitempty"`
	NrCgis      []common_data.Ncgi            `json:"nrCgis,omitempty"`
	GRanNodeIds []common_data.GlobalRanNodeId `json:"gRanNodeIds,omitempty"`
	Tais        []common_data.Tai             `json:"tais,omitempty"`
	// This schema uses 'oneOf' for its components (Ecgis, NrCgis, GRanNodeIds, Tais),
	// meaning exactly one of these should be present. Go doesn't have direct 'oneOf' for structs,
	// so you'd implement validation logic if strict adherence is needed.
}

// CollectiveBehaviourFilter from TS29517_Naf_EventExposure.yaml
// Represents the parameter type for collective behaviour information filtering.
type CollectiveBehaviourFilter struct {
	CollectiveAttribute *string `json:"collectiveAttribute,omitempty"` // e.g., "URBAN", "RURAL"
	DataProcessingType  *string `json:"dataProcessingType,omitempty"`  // e.g., "AGGREGATION"
	// This schema uses 'oneOf' for CollectiveAttribute and DataProcessingType
}

// ServiceExperienceInfoPerFlow from TS29517_Naf_EventExposure.yaml
// Contains service experience information per flow.
type ServiceExperienceInfoPerFlow struct {
	FlowId    int32               `json:"flowId,omitempty"`
	SvcExp    *float32            `json:"svcExp,omitempty"` // Service experience value
	RxBytes   *int64              `json:"rxBytes,omitempty"`
	TxBytes   *int64              `json:"txBytes,omitempty"`
	SvcIpAddr *common_data.IpAddr `json:"svcIpAddr,omitempty"`
	UeIpAddr  *common_data.IpAddr `json:"ueIpAddr,omitempty"`
	// Add other fields as per TS29517 ServiceExperienceInfoPerFlow schema
}

// CommunicationCollection from TS29517_Naf_EventExposure.yaml
// Represents a collection of communication information.
type CommunicationCollection struct {
	CommType     string `json:"commType,omitempty"` // e.g., "SESSION", "TRANSACTION"
	CommDuration int32  `json:"commDuration,omitempty"`
	// Add other fields as per TS29517 CommunicationCollection schema
}

// FlowInfo from TS29122_CommonData.yaml
// Represents a flow information.
type FlowInfo struct {
	// This struct is part of a larger `Flow` type in TS29122.
	// For simplicity, here we include basic fields if any.
	FlowId          *int32                           `json:"flowId,omitempty"`
	EthFlows        []common_data.EthFlowDescription `json:"ethFlows,omitempty"`
	IpFlows         []common_data.IpFlowDescription  `json:"ipFlows,omitempty"`
	PacketFilterSet common_data.PacketFilterSet      `json:"packetFilterSet,omitempty"`
	// Add other fields as per TS29122 FlowInfo schema
}

// AddrFqdn from TS29517_Naf_EventExposure.yaml
// Represents an FQDN address.
type AddrFqdn struct {
	Fqdn common_data.Fqdn `json:"fqdn"`
	Port *int32           `json:"port,omitempty"`
	// Add other fields as per TS29517 AddrFqdn schema
}

// PerformanceData from TS29517_Naf_EventExposure.yaml
// Represents performance data.
type PerformanceData struct {
	PerfMetric string   `json:"perfMetric,omitempty"` // e.g., "LATENCY", "THROUGHPUT"
	PerfValue  *float32 `json:"perfValue,omitempty"`
	// Add other fields as per TS29517 PerformanceData schema
}

// BdtReferenceId from TS29122_CommonData.yaml
// Contains a BDT Reference ID.
type BdtReferenceId string

// TimeWindow from TS29122_CommonData.yaml
// Represents a time window.
type TimeWindow struct {
	StartTime common_data.DateTime `json:"startTime"`
	EndTime   common_data.DateTime `json:"endTime"`
}

// GeographicalCoordinates from TS29572_Nlmf_Location.yaml
// Represents geographical coordinates.
type GeographicalCoordinates struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// GeographicArea from TS29572_Nlmf_Location.yaml
// Represents a geographic area.
type GeographicArea struct {
	Circle   *common_data.Circle        `json:"circle,omitempty"`
	Ellipses []common_data.EllipsoidArc `json:"ellipses,omitempty"`
	Polygons []common_data.Polygon      `json:"polygons,omitempty"`
	// This schema uses 'oneOf' for Circle, Ellipses, Polygons, meaning one of these should be present.
}

// BaseEventCollection from TS26512_EventExposure.yaml
// Abstract base data type describing a collection of event records
type BaseEventCollection struct {
	CollectionTimestamp common_data.DateTime `json:"collectionTimestamp"`
	StartTimestamp      common_data.DateTime `json:"startTimestamp"`
	EndTimestamp        common_data.DateTime `json:"endTimestamp"`
	SampleCount         int32                `json:"sampleCount"`
	StreamingDirection  string               `json:"streamingDirection"` // "UL", "DL", "BIDIRECTIONAL"
	Summarisations      []interface{}        `json:"summarisations"`     // This is an array of unspecified objects
	Records             []interface{}        `json:"records"`            // This is an array of unspecified objects
}

// BaseEventRecord from TS26512_EventExposure.yaml
// Abstract base data type describing a single event record.
type BaseEventRecord struct {
	Timestamp      common_data.DateTime `json:"timestamp"`
	CorrelationId  string               `json:"correlationId,omitempty"`
	RecordingOrder int32                `json:"recordingOrder"`
	// Add other common fields if any
}

// UnidirectionalQoSSpecification from TS26512_CommonData.yaml
// Placeholder as TS26512_CommonData.yaml was not provided.
type UnidirectionalQoSSpecification struct {
	// Example fields
	MaxBitRate string `json:"maxBitRate,omitempty"`
}

// MediaStreamingAccess from TS26512_CommonData.yaml
// Placeholder as TS26512_CommonData.yaml was not provided.
type MediaStreamingAccess struct {
	// Example fields
	AccessType string `json:"accessType,omitempty"` // e.g., "3GPP_ACCESS", "NON_3GPP_ACCESS"
}

// Note: For fields that use 'oneOf' or 'anyOf' in the OpenAPI spec (e.g., `GNSSServArea`, `NetworkAreaInfo`, `GeographicArea`),
// the Go structs represent all possible fields. You would typically need to implement custom JSON marshalling/unmarshalling
// logic or validation to enforce the 'oneOf'/'anyOf' constraints at runtime if strict adherence is required.
