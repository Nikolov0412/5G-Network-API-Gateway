// Package common_data contains models for 3GPP TS 29.519 Application Data API
package common_data

import (
	"time"
)

// TrafficInfluData represents Traffic Influence Data
type TrafficInfluData struct {
	UpPathChgNotifCorreId string                  `json:"upPathChgNotifCorreId,omitempty"`
	AppReloInd            bool                    `json:"appReloInd,omitempty"`
	AfAppId               string                  `json:"afAppId,omitempty"`
	Dnn                   string                  `json:"dnn,omitempty"`
	EthTrafficFilters     []EthFlowDescription    `json:"ethTrafficFilters,omitempty"`
	Snssai                *Snssai                 `json:"snssai,omitempty"`
	InterGroupId          string                  `json:"interGroupId,omitempty"`
	InterGroupIdList      []string                `json:"interGroupIdList,omitempty"`
	SubscriberCatList     []string                `json:"subscriberCatList,omitempty"`
	Supi                  string                  `json:"supi,omitempty"`
	TrafficFilters        []FlowInfo              `json:"trafficFilters,omitempty"`
	TrafficRoutes         []RouteToLocation       `json:"trafficRoutes,omitempty"`
	SfcIdDl               string                  `json:"sfcIdDl,omitempty"`
	SfcIdUl               string                  `json:"sfcIdUl,omitempty"`
	Metadata              *Metadata               `json:"metadata,omitempty"`
	TraffCorreInd         bool                    `json:"traffCorreInd,omitempty"`
	TfcCorreInfo          *TrafficCorrelationInfo `json:"tfcCorreInfo,omitempty"`
	ValidStartTime        *time.Time              `json:"validStartTime,omitempty"`
	ValidEndTime          *time.Time              `json:"validEndTime,omitempty"`
	TempValidities        []TemporalValidity      `json:"tempValidities,omitempty"`
	NwAreaInfo            *NetworkAreaInfo        `json:"nwAreaInfo,omitempty"`
	UpPathChgNotifUri     string                  `json:"upPathChgNotifUri,omitempty"`
	Headers               []string                `json:"headers,omitempty"`
	SubscribedEvents      []SubscribedEvent       `json:"subscribedEvents,omitempty"`
	DnaiChgType           string                  `json:"dnaiChgType,omitempty"`
	AfAckInd              bool                    `json:"afAckInd,omitempty"`
	AddrPreserInd         bool                    `json:"addrPreserInd,omitempty"`
	MaxAllowedUpLat       uint                    `json:"maxAllowedUpLat,omitempty"`
	SimConnInd            bool                    `json:"simConnInd,omitempty"`
	SimConnTerm           uint                    `json:"simConnTerm,omitempty"`
	SupportedFeatures     string                  `json:"supportedFeatures,omitempty"`
	ResUri                string                  `json:"resUri,omitempty"`
	ResetIds              []string                `json:"resetIds,omitempty"`
	NscSuppFeats          map[string]string       `json:"nscSuppFeats,omitempty"`
}

// TrafficInfluDataPatch represents updates to Traffic Influence Data
type TrafficInfluDataPatch struct {
	UpPathChgNotifCorreId string                  `json:"upPathChgNotifCorreId,omitempty"`
	AppReloInd            bool                    `json:"appReloInd,omitempty"`
	EthTrafficFilters     []EthFlowDescription    `json:"ethTrafficFilters,omitempty"`
	TrafficFilters        []FlowInfo              `json:"trafficFilters,omitempty"`
	TrafficRoutes         []RouteToLocation       `json:"trafficRoutes,omitempty"`
	SfcIdDl               *string                 `json:"sfcIdDl,omitempty"`
	SfcIdUl               *string                 `json:"sfcIdUl,omitempty"`
	Metadata              *Metadata               `json:"metadata,omitempty"`
	TraffCorreInd         bool                    `json:"traffCorreInd,omitempty"`
	TfcCorreInfo          *TrafficCorrelationInfo `json:"tfcCorreInfo,omitempty"`
	ValidStartTime        *time.Time              `json:"validStartTime,omitempty"`
	ValidEndTime          *time.Time              `json:"validEndTime,omitempty"`
	TempValidities        []TemporalValidity      `json:"tempValidities,omitempty"`
	NwAreaInfo            *NetworkAreaInfo        `json:"nwAreaInfo,omitempty"`
	UpPathChgNotifUri     string                  `json:"upPathChifNotifUri,omitempty"`
	Headers               []string                `json:"headers,omitempty"`
	AfAckInd              bool                    `json:"afAckInd,omitempty"`
	AddrPreserInd         bool                    `json:"addrPreserInd,omitempty"`
	MaxAllowedUpLat       uint                    `json:"maxAllowedUpLat,omitempty"`
	SimConnInd            bool                    `json:"simConnInd,omitempty"`
	SimConnTerm           uint                    `json:"simConnTerm,omitempty"`
}

// TrafficInfluSub represents a Traffic Influence Subscription
type TrafficInfluSub struct {
	Dnns                []string                `json:"dnns,omitempty"`
	Snssais             []Snssai                `json:"snssais,omitempty"`
	InternalGroupIds    []string                `json:"internalGroupIds,omitempty"`
	InternalGroupIdsAdd []string                `json:"internalGroupIdsAdd,omitempty"`
	SubscriberCatList   []string                `json:"subscriberCatList,omitempty"`
	Supis               []string                `json:"supis,omitempty"`
	NotificationUri     string                  `json:"notificationUri"`
	Expiry              *time.Time              `json:"expiry,omitempty"`
	SupportedFeatures   string                  `json:"supportedFeatures,omitempty"`
	ResetIds            []string                `json:"resetIds,omitempty"`
	ImmRep              bool                    `json:"immRep,omitempty"`
	ImmReports          []TrafficInfluDataNotif `json:"immReports,omitempty"`
}

// TrafficInfluDataNotif represents Traffic Influence Data Notification
type TrafficInfluDataNotif struct {
	ResUri           string           `json:"resUri"`
	TrafficInfluData TrafficInfluData `json:"trafficInfluData,omitempty"`
}

// PfdDataForAppExt represents PFD data for an application
type PfdDataForAppExt struct {
	ApplicationId string       `json:"applicationId"`
	Pfds          []PfdContent `json:"pfds"`
	CachingTime   *time.Time   `json:"cachingTime,omitempty"`
	CachingTimer  uint         `json:"cachingTimer,omitempty"`
	SuppFeat      string       `json:"suppFeat,omitempty"`
	ResetIds      []string     `json:"resetIds,omitempty"`
	AllowedDelay  uint         `json:"allowedDelay,omitempty"`
}

// BdtPolicyData represents BDT Policy Data
type BdtPolicyData struct {
	InterGroupId string   `json:"interGroupId,omitempty"`
	Supi         string   `json:"supi,omitempty"`
	BdtRefId     string   `json:"bdtRefId"`
	Dnn          string   `json:"dnn,omitempty"`
	Snssai       *Snssai  `json:"snssai,omitempty"`
	ResUri       string   `json:"resUri,omitempty"`
	ResetIds     []string `json:"resetIds,omitempty"`
}

// BdtPolicyDataPatch represents updates to BDT Policy Data
type BdtPolicyDataPatch struct {
	BdtRefId string `json:"bdtRefId"`
}

// IptvConfigData represents IPTV Configuration Data
type IptvConfigData struct {
	Supi          string                            `json:"supi,omitempty"`
	InterGroupId  string                            `json:"interGroupId,omitempty"`
	Dnn           string                            `json:"dnn,omitempty"`
	Snssai        *Snssai                           `json:"snssai,omitempty"`
	AfAppId       string                            `json:"afAppId"`
	MultiAccCtrls map[string]MulticastAccessControl `json:"multiAccCtrls"`
	SuppFeat      string                            `json:"suppFeat,omitempty"`
	ResUri        string                            `json:"resUri,omitempty"`
	ResetIds      []string                          `json:"resetIds,omitempty"`
}

// ServiceParameterData represents Service Parameter Data
type ServiceParameterData struct {
	AppId                  string                 `json:"appId,omitempty"`
	Dnn                    string                 `json:"dnn,omitempty"`
	Snssai                 *Snssai                `json:"snssai,omitempty"`
	InterGroupId           string                 `json:"interGroupId,omitempty"`
	Supi                   string                 `json:"supi,omitempty"`
	UeIpv4                 string                 `json:"ueIpv4,omitempty"`
	UeIpv6                 string                 `json:"ueIpv6,omitempty"`
	UeMac                  string                 `json:"ueMac,omitempty"`
	AnyUeInd               bool                   `json:"anyUeInd,omitempty"`
	RoamUeNetDescs         []NetworkDescription   `json:"roamUeNetDescs,omitempty"`
	ParamOverPc5           *ParameterOverPc5      `json:"paramOverPc5,omitempty"`
	ParamOverUu            *ParameterOverUu       `json:"paramOverUu,omitempty"`
	A2xParamsPc5           *A2xParamsPc5          `json:"a2xParamsPc5,omitempty"`
	ParamForProSeDd        *ParamForProSeDd       `json:"paramForProSeDd,omitempty"`
	ParamForProSeDc        *ParamForProSeDc       `json:"paramForProSeDc,omitempty"`
	ParamForProSeU2NRelUe  *ParamForProSeU2NRelUe `json:"paramForProSeU2NRelUe,omitempty"`
	ParamForProSeRemUe     *ParamForProSeRemUe    `json:"paramForProSeRemUe,omitempty"`
	ParamForProSeU2URelUe  *ParamForProSeU2URelUe `json:"paramForProSeU2URelUe,omitempty"`
	ParamForProSeEndUe     *ParamForProSeEndUe    `json:"paramForProSeEndUe,omitempty"`
	UrspGuidance           []UrspRuleRequest      `json:"urspGuidance,omitempty"`
	Tnaps                  []string               `json:"tnaps,omitempty"`
	DeliveryEvents         []Event                `json:"deliveryEvents,omitempty"`
	PolicDelivNotifCorreId string                 `json:"policDelivNotifCorreId,omitempty"`
	PolicDelivNotifUri     string                 `json:"policDelivNotifUri,omitempty"`
	SuppFeat               string                 `json:"suppFeat,omitempty"`
	ResUri                 string                 `json:"resUri,omitempty"`
	Headers                []string               `json:"headers,omitempty"`
	ResetIds               []string               `json:"resetIds,omitempty"`
	ParamForRangingSlPos   *ParamForRangingSlPos  `json:"paramForRangingSlPos,omitempty"`
	MappingInfo            *MappingInfo           `json:"mappingInfo,omitempty"`
}

// ServiceParameterDataPatch represents updates to Service Parameter Data
type ServiceParameterDataPatch struct {
	ParamOverPc5          *ParameterOverPc5Rm      `json:"paramOverPc5,omitempty"`
	ParamOverUu           *ParameterOverUuRm       `json:"paramOverUu,omitempty"`
	A2xParamsPc5          *A2xParamsPc5Rm          `json:"a2xParamsPc5,omitempty"`
	ParamForProSeDd       *ParamForProSeDdRm       `json:"paramForProSeDd,omitempty"`
	ParamForProSeDc       *ParamForProSeDcRm       `json:"paramForProSeDc,omitempty"`
	ParamForProSeU2NRelUe *ParamForProSeU2NRelUeRm `json:"paramForProSeU2NRelUe,omitempty"`
	ParamForProSeRemUe    *ParamForProSeRemUeRm    `json:"paramForProSeRemUe,omitempty"`
	ParamForProSeU2URelUE *ParamForProSeU2URelUeRm `json:"paramForProSeU2URelUE,omitempty"`
	ParamForProSeEndUe    *ParamForProSeEndUeRm    `json:"paramForProSeEndUe,omitempty"`
	UrspInfluence         []UrspRuleRequest        `json:"urspInfluence,omitempty"` // Deprecated
	UrspGuidance          []UrspRuleRequest        `json:"urspGuidance,omitempty"`
	Tnaps                 []string                 `json:"tnaps,omitempty"`
	DeliveryEvents        []Event                  `json:"deliveryEvents,omitempty"`
	PolicDelivNotifUri    string                   `json:"policDelivNotifUri,omitempty"`
	Headers               []string                 `json:"headers,omitempty"`
	ParamForRangingSlPos  *ParamForRangingSlPosRm  `json:"paramForRangingSlPos,omitempty"`
	MappingInfo           *MappingInfoRm           `json:"mappingInfo,omitempty"`
}

// AmInfluData represents AM Influence Data
type AmInfluData struct {
	AppIds            []string                  `json:"appIds,omitempty"`
	DnnSnssaiInfos    []DnnSnssaiInformation    `json:"dnnSnssaiInfos,omitempty"`
	InterGroupId      string                    `json:"interGroupId,omitempty"`
	Supi              string                    `json:"supi,omitempty"`
	AnyUeInd          bool                      `json:"anyUeInd,omitempty"`
	RoamUePlmnIds     []PlmnId                  `json:"roamUePlmnIds,omitempty"`
	PolicyDuration    uint                      `json:"policyDuration,omitempty"`
	EvSubs            []AmInfluEvent            `json:"evSubs,omitempty"`
	NotifUri          string                    `json:"notifUri,omitempty"`
	NotifCorrId       string                    `json:"notifCorrId,omitempty"`
	Headers           []string                  `json:"headers,omitempty"`
	ThruReq           bool                      `json:"thruReq,omitempty"`
	CovReq            []ServiceAreaCoverageInfo `json:"covReq,omitempty"`
	SupportedFeatures string                    `json:"supportedFeatures,omitempty"`
	ResUri            string                    `json:"resUri,omitempty"`
	ResetIds          []string                  `json:"resetIds,omitempty"`
}

// AmInfluDataPatch represents updates to AM Influence Data
type AmInfluDataPatch struct {
	AppIds         []string                  `json:"appIds,omitempty"`
	DnnSnssaiInfos []DnnSnssaiInformation    `json:"dnnSnssaiInfos,omitempty"`
	EvSubs         []AmInfluEvent            `json:"evSubs,omitempty"`
	Headers        []string                  `json:"headers,omitempty"`
	ThruReq        *bool                     `json:"thruReq,omitempty"`
	NotifUri       string                    `json:"notifUri,omitempty"`
	NotifCorrId    string                    `json:"notifCorrId,omitempty"`
	CovReq         []ServiceAreaCoverageInfo `json:"covReq,omitempty"`
}

// ApplicationDataSubs represents Application Data Subscription
type ApplicationDataSubs struct {
	NotificationUri   string                       `json:"notificationUri"`
	DataFilters       []DataFilter                 `json:"dataFilters,omitempty"`
	Expiry            *time.Time                   `json:"expiry,omitempty"`
	ImmRep            bool                         `json:"immRep,omitempty"`
	AmInfluEntries    []AmInfluData                `json:"amInfluEntries,omitempty"`
	SupportedFeatures string                       `json:"supportedFeatures,omitempty"`
	ResetIds          []string                     `json:"resetIds,omitempty"`
	ImmReports        []ApplicationDataChangeNotif `json:"immReports,omitempty"`
}

// ApplicationDataChangeNotif represents Application Data Change Notification
type ApplicationDataChangeNotif struct {
	IptvConfigData *IptvConfigData        `json:"iptvConfigData,omitempty"`
	PfdData        *PfdChangeNotification `json:"pfdData,omitempty"`
	BdtPolicyData  *BdtPolicyData         `json:"bdtPolicyData,omitempty"`
	ResUri         string                 `json:"resUri"`
	SerParamData   *ServiceParameterData  `json:"serParamData,omitempty"`
	AmInfluData    *AmInfluData           `json:"amInfluData,omitempty"`
	DnaiEasData    *DnaiEasMapping        `json:"dnaiEasData,omitempty"`
	AfReqQosData   *AfRequestedQosData    `json:"afReqQosData,omitempty"`
	EcsAddrData    *EcsAddrData           `json:"ecsAddrData,omitempty"`
}

// DataFilter represents a data filter for subscriptions
type DataFilter struct {
	DataInd          DataInd                `json:"dataInd"`
	Dnns             []string               `json:"dnns,omitempty"`
	Snssais          []Snssai               `json:"snssais,omitempty"`
	InternalGroupIds []string               `json:"internalGroupIds,omitempty"`
	Supis            []string               `json:"supis,omitempty"`
	AppIds           []string               `json:"appIds,omitempty"`
	UeIpv4s          []string               `json:"ueIpv4s,omitempty"`
	UeIpv6s          []string               `json:"ueIpv6s,omitempty"`
	UeMacs           []string               `json:"ueMacs,omitempty"`
	AnyUeInd         bool                   `json:"anyUeInd,omitempty"`
	DnnSnssaiInfos   []DnnSnssaiInformation `json:"dnnSnssaiInfos,omitempty"`
	Dnais            []string               `json:"dnais,omitempty"`
}

// TrafficCorrelationInfo represents Traffic Correlation Information
type TrafficCorrelationInfo struct {
	CorrType       string                    `json:"corrType,omitempty"`
	TfcCorrId      string                    `json:"tfcCorrId,omitempty"`
	ComEasIpv4Addr string                    `json:"comEasIpv4Addr,omitempty"`
	ComEasIpv6Addr string                    `json:"comEasIpv6Addr,omitempty"`
	FqdnRange      []FqdnPatternMatchingRule `json:"fqdnRange,omitempty"`
	NotifUri       string                    `json:"notifUri,omitempty"`
	NotifCorrId    string                    `json:"notifCorrId,omitempty"`
}

// AfRequestedQosData represents AF Requested QoS Data
type AfRequestedQosData struct {
	Supi           string                               `json:"supi,omitempty"`
	InterGroupId   string                               `json:"interGroupId,omitempty"`
	AfAppId        string                               `json:"afAppId,omitempty"`
	Dnn            string                               `json:"dnn,omitempty"`
	SliceInfo      *Snssai                              `json:"sliceInfo,omitempty"`
	EvSubsc        *EventsSubscReqData                  `json:"evSubsc,omitempty"`
	FlowInfo       []FlowInfo                           `json:"flowInfo,omitempty"`
	EthFlowInfo    []EthFlowDescription                 `json:"ethFlowInfo,omitempty"`
	EnEthFlowInfo  []EthFlowInfo                        `json:"enEthFlowInfo,omitempty"`
	QosReference   string                               `json:"qosReference,omitempty"`
	QosReqs        *QosRequirements                     `json:"qosReqs,omitempty"`
	AltSerReqs     []string                             `json:"altSerReqs,omitempty"`
	AltSerReqsData []AlternativeServiceRequirementsData `json:"altSerReqsData,omitempty"`
	DisUeNotif     bool                                 `json:"disUeNotif,omitempty"`
	MarBwDl        string                               `json:"marBwDl,omitempty"`
	MarBwUl        string                               `json:"marBwUl,omitempty"`
	MirBwDl        string                               `json:"mirBwDl,omitempty"`
	MirBwUl        string                               `json:"mirBwUl,omitempty"`
	TempInValidity *TemporalInValidity                  `json:"tempInValidity,omitempty"`
	Headers        []string                             `json:"headers,omitempty"`
	SuppFeat       string                               `json:"suppFeat,omitempty"`
}

// AfRequestedQosDataPatch represents updates to AF Requested QoS Data
type AfRequestedQosDataPatch struct {
	AfAppId        string                               `json:"afAppId,omitempty"`
	EvSubsc        *EventsSubscReqDataRm                `json:"evSubsc,omitempty"`
	FlowInfo       []FlowInfo                           `json:"flowInfo,omitempty"`
	EthFlowInfo    []EthFlowDescription                 `json:"ethFlowInfo,omitempty"`
	EnEthFlowInfo  []EthFlowInfo                        `json:"enEthFlowInfo,omitempty"`
	QosReference   string                               `json:"qosReference,omitempty"`
	QosReqs        *QosRequirementsRm                   `json:"qosReqs,omitempty"`
	AltSerReqs     []string                             `json:"altSerReqs,omitempty"`
	AltSerReqsData []AlternativeServiceRequirementsData `json:"altSerReqsData,omitempty"`
	DisUeNotif     *bool                                `json:"disUeNotif,omitempty"`
	TempInValidity *TemporalInValidity                  `json:"tempInValidity,omitempty"`
	Headers        []string                             `json:"headers,omitempty"`
}

// DnaiEasMapping represents DNAI to EAS Mapping
type DnaiEasMapping struct {
	DnaiEasInfos []DnaiEasInfo `json:"dnaiEasInfos"`
}

// DnaiEasInfo represents DNAI EAS Information
type DnaiEasInfo struct {
	Dnn        string                    `json:"dnn,omitempty"`
	Snssai     *Snssai                   `json:"snssai,omitempty"`
	Dnais      []string                  `json:"dnais"`
	EasIpAddrs []string                  `json:"easIpAddrs,omitempty"`
	Fqdns      []FqdnPatternMatchingRule `json:"fqdns,omitempty"`
}

// EcsAddrData represents ECS Address Data
type EcsAddrData struct {
	Self                string               `json:"self,omitempty"`
	EcsServerAddr       string               `json:"ecsServerAddr"`
	SpatialValidityCond *SpatialValidityCond `json:"spatialValidityCond,omitempty"`
	AnyUeInd            bool                 `json:"anyUeInd,omitempty"`
	InternalGroupId     string               `json:"internalGroupId,omitempty"`
	SuppFeat            string               `json:"suppFeat,omitempty"`
}

// QosRequirements represents QoS Requirements
type QosRequirements struct {
	MarBwUl          string               `json:"marBwUl,omitempty"`
	MarBwDl          string               `json:"marBwDl,omitempty"`
	MirBwUl          string               `json:"mirBwUl,omitempty"`
	MirBwDl          string               `json:"mirBwDl,omitempty"`
	TsnQos           *TsnQosContainer     `json:"tsnQos,omitempty"`
	TscaiTimeDom     uint                 `json:"tscaiTimeDom,omitempty"`
	TscaiInputDl     *TscaiInputContainer `json:"tscaiInputDl,omitempty"`
	TscaiInputUl     *TscaiInputContainer `json:"tscaiInputUl,omitempty"`
	CapBatAdaptation bool                 `json:"capBatAdaptation,omitempty"`
}

// QosRequirementsRm represents nullable QoS Requirements
type QosRequirementsRm struct {
	MarBwUl          string               `json:"marBwUl,omitempty"`
	MarBwDl          string               `json:"marBwDl,omitempty"`
	MirBwUl          string               `json:"mirBwUl,omitempty"`
	MirBwDl          string               `json:"mirBwDl,omitempty"`
	TsnQos           *TsnQosContainer     `json:"tsnQos,omitempty"`
	TscaiTimeDom     uint                 `json:"tscaiTimeDom,omitempty"`
	TscaiInputDl     *TscaiInputContainer `json:"tscaiInputDl,omitempty"`
	TscaiInputUl     *TscaiInputContainer `json:"tscaiInputUl,omitempty"`
	CapBatAdaptation bool                 `json:"capBatAdaptation,omitempty"`
}

// DataInd represents Data Indicator type
type DataInd string

const (
	DataIndPFD       DataInd = "PFD"
	DataIndIPTV      DataInd = "IPTV"
	DataIndBDT       DataInd = "BDT"
	DataIndSVC_PARAM DataInd = "SVC_PARAM"
	DataIndAM        DataInd = "AM"
	DataIndDNAI_EAS  DataInd = "DNAI_EAS"
	DataIndREQ_QOS   DataInd = "REQ_QOS"
	DataIndECS       DataInd = "ECS"
)

// CorrelationType represents Correlation Type
type CorrelationType string

const (
	CorrelationTypeCOMMON_DNAI CorrelationType = "COMMON_DNAI"
	CorrelationTypeCOMMON_EAS  CorrelationType = "COMMON_EAS"
)

// PfdContent represents PFD content
type PfdContent struct {
	PfdId        string   `json:"pfdId"`
	Fqdns        []string `json:"fqdns,omitempty"`
	IpFilter     string   `json:"ipFilter,omitempty"`
	Url          string   `json:"url,omitempty"`
	OutgAcc      string   `json:"outgAcc,omitempty"`
	AllowUeReloc bool     `json:"allowUeReloc,omitempty"`
}

// MulticastAccessControl represents Multicast Access Control
type MulticastAccessControl struct {
	AccCtrlProfId string `json:"accCtrlProfId"`
	Uri           string `json:"uri"`
}

// AmInfluEvent represents AM Influence Event
type AmInfluEvent struct {
	Event    string `json:"event"`
	Duration uint   `json:"duration,omitempty"`
}

// PfdChangeNotification represents PFD Change Notification
type PfdChangeNotification struct {
	ApplicationId string       `json:"applicationId"`
	RemovedPfdIds []string     `json:"removedPfdIds,omitempty"`
	PfdDatas      []PfdContent `json:"pfdDatas,omitempty"`
}

// EventsSubscReqData represents Events Subscription Request Data
type EventsSubscReqData struct {
	NotifUri    string                       `json:"notifUri"`
	EventIds    []EventId                    `json:"eventIds"`
	Expiry      *time.Time                   `json:"expiry,omitempty"`
	QosMonInfo  *QosMonitoringInformation    `json:"qosMonInfo,omitempty"`
	RepPeriod   uint                         `json:"repPeriod,omitempty"`
	ScheTime    *ScheduledCommunicationTime  `json:"scheTime,omitempty"`
	CompEncrypt bool                         `json:"compEncrypt,omitempty"`
	GroupIds    []string                     `json:"groupIds,omitempty"`
	UeIds       []string                     `json:"ueIds,omitempty"`
	MedSessInfo []MediaStreamingAccessRecord `json:"medSessInfo,omitempty"`
	TsfRelInd   bool                         `json:"tsfRelInd,omitempty"`
	TargetUe    *TargetUe                    `json:"targetUe,omitempty"`
	UpfInfo     []UpfInfo                    `json:"upfInfo,omitempty"`
	DnaiInfo    *DnaiInfo                    `json:"dnaiInfo,omitempty"`
	LocArea     *LocationArea                `json:"locArea,omitempty"`
	ResUri      string                       `json:"resUri,omitempty"`
	AnyUe       bool                         `json:"anyUe,omitempty"`
	SrcUe       *UeLocation                  `json:"srcUe,omitempty"`
}

// EventsSubscReqDataRm represents nullable Events Subscription Request Data
type EventsSubscReqDataRm struct {
	NotifUri    string                       `json:"notifUri,omitempty"`
	EventIds    []EventId                    `json:"eventIds,omitempty"`
	Expiry      *time.Time                   `json:"expiry,omitempty"`
	QosMonInfo  *QosMonitoringInformationRm  `json:"qosMonInfo,omitempty"`
	RepPeriod   uint                         `json:"repPeriod,omitempty"`
	ScheTime    *ScheduledCommunicationTime  `json:"scheTime,omitempty"`
	CompEncryp  bool                         `json:"compEncryp,omitempty"`
	GroupIds    []string                     `json:"groupIds,omitempty"`
	UeIds       []string                     `json:"ueIds,omitempty"`
	MedSessInfo []MediaStreamingAccessRecord `json:"medSessInfo,omitempty"`
	TsfRelInd   bool                         `json:"tsfRelInd,omitempty"`
	TargetUe    *TargetUe                    `json:"targetUe,omitempty"`
	UpfInfo     []UpfInfo                    `json:"upfInfo,omitempty"`
	DnaiInfo    *DnaiInfo                    `json:"dnaiInfo,omitempty"`
	LocArea     *LocationArea                `json:"locArea,omitempty"`
	ResUri      string                       `json:"resUri,omitempty"`
	AnyUe       bool                         `json:"anyUe,omitempty"`
	SrcUe       *UeLocation                  `json:"srcUe,omitempty"`
}

// EthFlowInfo represents Ethernet Flow Information
type EthFlowInfo struct {
	FlowId           uint                 `json:"flowId"`
	EthFlows         []EthFlowDescription `json:"ethFlows"`
	TsnQos           *TsnQosContainer     `json:"tsnQos,omitempty"`
	RedundantTransac bool                 `json:"redundantTransac,omitempty"`
}

// AlternativeServiceRequirementsData represents Alternative Service Requirements Data
type AlternativeServiceRequirementsData struct {
	ReqAn           string   `json:"reqAn"`
	SuppFeat        string   `json:"suppFeat,omitempty"`
	ResUri          string   `json:"resUri,omitempty"`
	ResetIds        []string `json:"resetIds,omitempty"`
	MaxAllowedUpLat uint     `json:"maxAllowedUpLat,omitempty"`
}

// TemporalInValidity represents Temporal InValidity
type TemporalInValidity struct {
	StartTime *time.Time `json:"startTime"`
	EndTime   *time.Time `json:"endTime"`
}

// TsnQosContainer represents TSN QoS Container
type TsnQosContainer struct {
	Mdbv       string `json:"mdbv,omitempty"`
	Msdbv      string `json:"msdbv,omitempty"`
	Apsn       bool   `json:"apsn,omitempty"`
	QoScr      bool   `json:"qoScr,omitempty"`
	MaxEthBwDl string `json:"maxEthBwDl,omitempty"`
	MaxEthBwUl string `json:"maxEthBwUl,omitempty"`
}

// TscaiInputContainer represents TSCAI Input Container
type TscaiInputContainer struct {
	TsTyp     string `json:"tsTyp"`
	PerInMs   uint   `json:"perInMs,omitempty"`
	BurstArvl string `json:"burstArvl,omitempty"`
}

// EthFlowDescription represents an Ethernet Flow Description
type EthFlowDescription struct {
	DestMacAddr    string             `json:"destMacAddr,omitempty"`
	EthType        string             `json:"ethType"`
	FComponents    []string           `json:"fComponents,omitempty"`
	SourceMacAddr  string             `json:"sourceMacAddr,omitempty"`
	VlanTags       []VlanTag          `json:"vlanTags,omitempty"`
	EthPduSessInfo *EthPduSessionInfo `json:"ethPduSessInfo,omitempty"`
	EthFlows       []string           `json:"ethFlows,omitempty"` // Example: ["0x0800", "0x0806"]
}

// FlowInfo represents Flow Information
type FlowInfo struct {
	FlowId          int32            `json:"flowId"`
	EthFlows        []string         `json:"ethFlows,omitempty"`
	Fqdns           []string         `json:"fqdns,omitempty"`
	Ips             []string         `json:"ips,omitempty"`
	IpTrafficFilter *IpTrafficFilter `json:"ipTrafficFilter,omitempty"`
	TcpFlows        []TcpFlow        `json:"tcpFlows,omitempty"`
	UdpFlows        []UdpFlow        `json:"udpFlows,omitempty"`
}

// RouteToLocation represents a Route to Location
type RouteToLocation struct {
	Dnai         string   `json:"dnai"`
	RouteProfId  string   `json:"routeProfId,omitempty"`
	TrafficDescs []string `json:"trafficDescs,omitempty"`
	UpfInfo      *UpfInfo `json:"upfInfo,omitempty"`
	EpsBearerId  int32    `json:"epsBearerId,omitempty"`
}

// Metadata represents Metadata
type Metadata map[string]string

// TemporalValidity represents Temporal Validity
type TemporalValidity struct {
	StartTime *time.Time `json:"startTime,omitempty"`
	EndTime   *time.Time `json:"endTime,omitempty"`
	Period    uint       `json:"period,omitempty"`
}

// NetworkAreaInfo represents Network Area Information
type NetworkAreaInfo struct {
	Ecgis    []Ecgi        `json:"ecgis,omitempty"`
	Ncgis    []Ncgi        `json:"ncgis,omitempty"`
	GernCels []GeranCellId `json:"gernCels,omitempty"`
	Tais     []Tai         `json:"tais,omitempty"`
}

// SubscribedEvent represents a Subscribed Event
type SubscribedEvent struct {
	EventType   string `json:"eventType"`
	CallbackUrl string `json:"callbackUrl,omitempty"`
	NotifMethod string `json:"notifMethod,omitempty"`
}

// NetworkDescription represents Network Description
type NetworkDescription struct {
	Dnn    string `json:"dnn"`
	Snssai Snssai `json:"snssai"`
}

// ParameterOverPc5 represents Parameter Over PC5
type ParameterOverPc5 struct {
	Param string `json:"param"`
}

// ParameterOverPc5Rm represents nullable Parameter Over PC5
type ParameterOverPc5Rm struct {
	Param string `json:"param,omitempty"`
}

// ParameterOverUu represents Parameter Over UU
type ParameterOverUu struct {
	Param string `json:"param"`
}

// ParameterOverUuRm represents nullable Parameter Over UU
type ParameterOverUuRm struct {
	Param string `json:"param,omitempty"`
}

// A2xParamsPc5 represents A2X Parameters over PC5
type A2xParamsPc5 struct {
	Param string `json:"param"`
}

// A2xParamsPc5Rm represents nullable A2X Parameters over PC5
type A2xParamsPc5Rm struct {
	Param string `json:"param,omitempty"`
}

// ParamForProSeDd represents Parameter for ProSe Direct Discovery
type ParamForProSeDd struct {
	Param string `json:"param"`
}

// ParamForProSeDdRm represents nullable Parameter for ProSe Direct Discovery
type ParamForProSeDdRm struct {
	Param string `json:"param,omitempty"`
}

// ParamForProSeDc represents Parameter for ProSe Direct Communication
type ParamForProSeDc struct {
	Param string `json:"param"`
}

// ParamForProSeDcRm represents nullable Parameter for ProSe Direct Communication
type ParamForProSeDcRm struct {
	Param string `json:"param,omitempty"`
}

// ParamForProSeU2NRelUe represents Parameter for ProSe UE-to-Network Relay UE
type ParamForProSeU2NRelUe struct {
	Param string `json:"param"`
}

// ParamForProSeU2NRelUeRm represents nullable Parameter for ProSe UE-to-Network Relay UE
type ParamForProSeU2NRelUeRm struct {
	Param string `json:"param,omitempty"`
}

// ParamForProSeRemUe represents Parameter for ProSe Remote UE
type ParamForProSeRemUe struct {
	Param string `json:"param"`
}

// ParamForProSeRemUeRm represents nullable Parameter for ProSe Remote UE
type ParamForProSeRemUeRm struct {
	Param string `json:"param,omitempty"`
}

// ParamForProSeU2URelUe represents Parameter for ProSe UE-to-UE Relay UE
type ParamForProSeU2URelUe struct {
	Param string `json:"param"`
}

// ParamForProSeU2URelUeRm represents nullable Parameter for ProSe UE-to-UE Relay UE
type ParamForProSeU2URelUeRm struct {
	Param string `json:"param,omitempty"`
}

// ParamForProSeEndUe represents Parameter for ProSe End UE
type ParamForProSeEndUe struct {
	Param string `json:"param"`
}

// ParamForProSeEndUeRm represents nullable Parameter for ProSe End UE
type ParamForProSeEndUeRm struct {
	Param string `json:"param,omitempty"`
}

// UrspRuleRequest represents URSP Rule Request
type UrspRuleRequest struct {
	UrspRuleId   string            `json:"urspRuleId"`
	Precedence   int32             `json:"precedence"`
	TrafficDescs []string          `json:"trafficDescs,omitempty"`
	RouteDescs   []string          `json:"routeDescs,omitempty"`
	PfdData      *PfdDataForAppExt `json:"pfdData,omitempty"`
	SrvId        string            `json:"srvId,omitempty"`
	AppId        string            `json:"appId,omitempty"`
	ResetIds     []string          `json:"resetIds,omitempty"`
}

// Event represents an Event
type Event struct {
	EventType string     `json:"eventType"`
	EventTime *time.Time `json:"eventTime,omitempty"`
}

// ParamForRangingSlPos represents Parameter for Ranging SL Positioning
type ParamForRangingSlPos struct {
	Param string `json:"param"`
}

// ParamForRangingSlPosRm represents nullable Parameter for Ranging SL Positioning
type ParamForRangingSlPosRm struct {
	Param string `json:"param,omitempty"`
}

// MappingInfo represents Mapping Information
type MappingInfo struct {
	MapType string `json:"mapType"`
	MapId   string `json:"mapId"`
}

// MappingInfoRm represents nullable Mapping Information
type MappingInfoRm struct {
	MapType string `json:"mapType,omitempty"`
	MapId   string `json:"mapId,omitempty"`
}

// DnnSnssaiInformation represents DNN S-NSSAI Information
type DnnSnssaiInformation struct {
	Dnn    string `json:"dnn"`
	Snssai Snssai `json:"snssai"`
}

// ServiceAreaCoverageInfo represents Service Area Coverage Information
type ServiceAreaCoverageInfo struct {
	NwAreaInfo *NetworkAreaInfo `json:"nwAreaInfo"`
	MaxLat     float32          `json:"maxLat,omitempty"`
	MaxLon     float32          `json:"maxLon,omitempty"`
}

// SpatialValidityCond represents Spatial Validity Condition
type SpatialValidityCond struct {
	GeographicalArea []GeographicalArea `json:"geographicalArea"`
}

// VlanTag represents a VLAN Tag
type VlanTag struct {
	VlanId int `json:"vlanId"`
	Pcp    int `json:"pcp,omitempty"`
	Cfi    int `json:"cfi,omitempty"`
}

// EthPduSessionInfo represents Ethernet PDU Session Information
type EthPduSessionInfo struct {
	PduSessionId string `json:"pduSessionId"`
}

// IpTrafficFilter represents an IP Traffic Filter
type IpTrafficFilter struct {
	SrcIpAddr  string `json:"srcIpAddr,omitempty"`
	DestIpAddr string `json:"destIpAddr,omitempty"`
	SrcPort    string `json:"srcPort,omitempty"`
	DestPort   string `json:"destPort,omitempty"`
	Protol     string `json:"protol,omitempty"`
	Direction  string `json:"direction,omitempty"`
	FlowLabel  string `json:"flowLabel,omitempty"`
}

// TcpFlow represents a TCP Flow
type TcpFlow struct {
	LocalPort  string `json:"localPort,omitempty"`
	RemotePort string `json:"remotePort,omitempty"`
	Protol     string `json:"protol,omitempty"`
}

// UdpFlow represents a UDP Flow
type UdpFlow struct {
	LocalPort  string `json:"localPort,omitempty"`
	RemotePort string `json:"remotePort,omitempty"`
	Protol     string `json:"protol,omitempty"`
}

// UpfInfo represents UPF Information
type UpfInfo struct {
	UpfId   string `json:"upfId,omitempty"`
	UpfName string `json:"upfName,omitempty"`
	Dnai    string `json:"dnai,omitempty"`
}

// Ecgi represents E-CGI
type Ecgi struct {
	PlmnId      PlmnId `json:"plmnId"`
	EutraCellId string `json:"eutraCellId"`
}

// GeranCellId represents GERAN Cell ID
type GeranCellId struct {
	PlmnId PlmnId `json:"plmnId"`
	Lac    string `json:"lac"`
	Ci     string `json:"ci"`
}

// QosMonitoringInformation represents QoS Monitoring Information
type QosMonitoringInformation struct {
	ReqQosMon    bool   `json:"reqQosMon"`
	ReqQosMonVal string `json:"reqQosMonVal,omitempty"`
	RepThresh    string `json:"repThresh,omitempty"`
	RepPeriod    uint   `json:"repPeriod,omitempty"`
}

// QosMonitoringInformationRm represents nullable QoS Monitoring Information
type QosMonitoringInformationRm struct {
	ReqQosMon    bool   `json:"reqQosMon,omitempty"`
	ReqQosMonVal string `json:"reqQosMonVal,omitempty"`
	RepThresh    string `json:"repThresh,omitempty"`
	RepPeriod    uint   `json:"repPeriod,omitempty"`
}

// ScheduledCommunicationTime represents Scheduled Communication Time
type ScheduledCommunicationTime struct {
	StartTime         *time.Time `json:"startTime,omitempty"`
	StopTime          *time.Time `json:"stopTime,omitempty"`
	DailyStartingTime []string   `json:"dailyStartingTime,omitempty"`
	DailyStoppingTime []string   `json:"dailyStoppingTime,omitempty"`
	DaysOfWeek        string     `json:"daysOfWeek,omitempty"`
}

// MediaStreamingAccessRecord represents Media Streaming Access Record
type MediaStreamingAccessRecord struct {
	MedSessId      string      `json:"medSessId"`
	SdfMethod      SdfMethod   `json:"sdfMethod"`
	CacheStatus    CacheStatus `json:"cacheStatus"`
	TimeAccessInfo *time.Time  `json:"timeAccessInfo,omitempty"`
}

const (
	CacheStatusHIT     CacheStatus = "HIT"
	CacheStatusMISS    CacheStatus = "MISS"
	CacheStatusEXPIRED CacheStatus = "EXPIRED"
)

// TargetUe represents Target UE
type TargetUe struct {
	Supi     string  `json:"supi,omitempty"`
	AnyUe    bool    `json:"anyUe,omitempty"`
	GroupId  string  `json:"groupId,omitempty"`
	Dnn      string  `json:"dnn,omitempty"`
	Snssai   *Snssai `json:"snssai,omitempty"`
	Ipv4Addr string  `json:"ipv4Addr,omitempty"`
	Ipv6Addr string  `json:"ipv6Addr,omitempty"`
	MacAddr  string  `json:"macAddr,omitempty"`
}

// DnaiInfo represents DNAI Information
type DnaiInfo struct {
	Dnai   string  `json:"dnai"`
	Dnn    string  `json:"dnn,omitempty"`
	Snssai *Snssai `json:"snssai,omitempty"`
}

// LocationArea represents Location Area
type LocationArea struct {
	GeographicalArea []GeographicalArea `json:"geographicalArea,omitempty"`
	CivicAddress     *CivicAddress      `json:"civicAddress,omitempty"`
	TzOffset         string             `json:"tzOffset,omitempty"`
	NtzOffset        string             `json:"ntzOffset,omitempty"`
}

// UeLocation represents UE Location
type UeLocation struct {
	LocationEstimate string     `json:"locationEstimate"`
	LocationAccuracy string     `json:"locationAccuracy,omitempty"`
	Altitude         float64    `json:"altitude,omitempty"`
	Timestamp        *time.Time `json:"timestamp,omitempty"`
}

// GeographicalArea represents Geographical Area
type GeographicalArea struct {
	Shape            string   `json:"shape"`
	CoordinateSystem string   `json:"coordinateSystem,omitempty"`
	Point            *Point   `json:"point,omitempty"`
	Polygon          []Point  `json:"polygon,omitempty"`
	Circle           *Circle  `json:"circle,omitempty"`
	Ellipse          *Ellipse `json:"ellipse,omitempty"`
	Arc              *Arc     `json:"arc,omitempty"`
}

// CivicAddress represents Civic Address
type CivicAddress struct {
	Country   string `json:"country,omitempty"`
	A1        string `json:"A1,omitempty"`        // national subdivision (state, province, canton)
	A2        string `json:"A2,omitempty"`        // county, parish, borough
	A3        string `json:"A3,omitempty"`        // city, township
	A4        string `json:"A4,omitempty"`        // city division, district, metropolitan area
	A5        string `json:"A5,omitempty"`        // street, block
	A6        string `json:"A6,omitempty"`        // leading street direction
	Prd       string `json:"PRD,omitempty"`       // premise type (building, apartment, office)
	Prm       string `json:"PRM,omitempty"`       // premise identifier (house number, building name)
	PoBox     string `json:"POB,omitempty"`       // post office box
	Ext       string `json:"EXT,omitempty"`       // additional location information
	Loc       string `json:"LOC,omitempty"`       // floor, apartment, suite
	Nam       string `json:"NAM,omitempty"`       // name (occupant, company)
	PC        string `json:"PC,omitempty"`        // postal code
	Bldg      string `json:"BLDG,omitempty"`      // building name
	Unit      string `json:"UNIT,omitempty"`      // unit (apartment, suite)
	Flr       string `json:"FLR,omitempty"`       // floor
	Room      string `json:"ROOM,omitempty"`      // room
	HseNum    string `json:"HSE_NUM,omitempty"`   // house number
	Strt      string `json:"STRT,omitempty"`      // street name
	Landmk    string `json:"LANDMK,omitempty"`    // landmark or vanity address
	Addcode   string `json:"ADDCODE,omitempty"`   // additional code
	Separator string `json:"SEPARATOR,omitempty"` // separator for civic address elements
}

// Point represents a Point
type Point struct {
	Lat float32 `json:"lat"`
	Lon float32 `json:"lon"`
}

// Polygon represents a Polygon
type Polygon []Point

// Circle represents a Circle
type Circle struct {
	Point  Point   `json:"point"`
	Radius float32 `json:"radius"`
}

// Ellipse represents an Ellipse
type Ellipse struct {
	Point       Point   `json:"point"`
	SemiAxis    float32 `json:"semiAxis"`
	Orientation float32 `json:"orientation"`
	MajorAxis   float32 `json:"majorAxis"`
}

// Arc represents an Arc
type Arc struct {
	Point       Point   `json:"point"`
	InnerRadius float32 `json:"innerRadius"`
	OuterRadius float32 `json:"outerRadius"`
	StartAngle  float32 `json:"startAngle"`
	EndAngle    float32 `json:"endAngle"`
}

// FqdnPatternMatchingRule represents FQDN Pattern Matching Rule
type FqdnPatternMatchingRule struct {
	Pattern string `json:"pattern"`
	Matched bool   `json:"matched,omitempty"`
}

// EventId represents Event ID
type EventId string

const (
	EventIdSAC                            EventId = "SAC" // Service Area Coverage
	EventIdUE_REACHABILITY                EventId = "UE_REACHABILITY"
	EventIdLOCATION_REPORT                EventId = "LOCATION_REPORT"
	EventIdAVAILABILITY_AFTER_DDN_FAILURE EventId = "AVAILABILITY_AFTER_DDN_FAILURE"
	EventIdDN_CHANGE                      EventId = "DN_CHANGE"
	EventIdCONN_EST                       EventId = "CONN_EST"
	EventIdCOMM_FAIL                      EventId = "COMM_FAIL"
	EventIdLOSS_OF_CONNECTIVITY           EventId = "LOSS_OF_CONNECTIVITY"
	EventIdUE_SPEED_CHANGE                EventId = "UE_SPEED_CHANGE"
	EventIdTRE_REACHABILITY               EventId = "TRE_REACHABILITY"
	EventIdEXCEPTIONAL_PERIODIC_REPORTING EventId = "EXCEPTIONAL_PERIODIC_REPORTING"
)
