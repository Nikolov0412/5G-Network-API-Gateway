package models

import (
	"5g/common_data"
	"encoding/json"
)

// TrafficInfluDataSub Represents an Individual traffic influence subscription data.
type TrafficInfluDataSub struct {
	SubscriptionId    string                            `json:subscriptionId`
	NotifUri          common_data.Uri                   `json:"notifUri"`
	NotifCorrId       string                            `json:"notifCorrId"`                // Notification correlation identifier.
	Dnns              []common_data.Dnn                 `json:"dnns,omitempty"`             // Each element identifies a DNN.
	Snssais           []common_data.Snssai              `json:"snssais,omitempty"`          // Each element identifies a slice.
	InternalGroupIds  []common_data.GroupId             `json:"internalGroupIds,omitempty"` // Each element identifies a group of users.
	Supis             []common_data.Supi                `json:"supis,omitempty"`            // Each element identifies the user.
	AnyUe             bool                              `json:"anyUe,omitempty"`            // Identifies any UE when setting to "true". Default value is "false" if omitted.
	RptInfo           *common_data.ReportingInformation `json:"rptInfo,omitempty"`
	ImmReports        []TrafficInfluData                `json:"immReports,omitempty"` // Immediate report with Traffic Influence Data that match this subscription.
	SupportedFeatures *common_data.SupportedFeatures    `json:"supportedFeatures,omitempty"`
}

// TrafficInfluDataNotify Represents notifications for traffic influence data.
type TrafficInfluDataNotify struct {
	NotifCorrId        string             `json:"notifCorrId"`        // Notification correlation identifier.
	EventNotifications []TrafficInfluData `json:"eventNotifications"` // Notifications about Individual Events.
}

// TrafficInfluData Represents the traffic influence data.
type TrafficInfluData struct {
	AfAppId           *string                          `json:"afAppId,omitempty"` // String uniquely identifying a NF instance.
	EthFlows          []common_data.EthFlowDescription `json:"ethFlows,omitempty"`
	ImgMtApplicValues []PfdDataForApp                  `json:"imgMtApplicValues,omitempty"`
	IpTrafficFilter   *common_data.IpTrafficFilter     `json:"ipTrafficFilter,omitempty"`
	SvcArea           *common_data.ServiceArea         `json:"svcArea,omitempty"`
	TraInfluType      *TrafficInfluenceType            `json:"traInfluType,omitempty"`
	UpPathChgNotifUri *common_data.Uri                 `json:"upPathChgNotifUri,omitempty"`
	TrafficRoutes     []RouteInfo                      `json:"trafficRoutes,omitempty"`
	Snssai            *common_data.Snssai              `json:"snssai,omitempty"`
	Dnn               *common_data.Dnn                 `json:"dnn,omitempty"`
	InternalGroupIds  []common_data.GroupId            `json:"internalGroupIds,omitempty"`
	Supis             []common_data.Supi               `json:"supis,omitempty"`
	AppReloc          *bool                            `json:"appReloc,omitempty"`          // Indicates whether the AF has allowed the relocation of the application or not.
	OldPccRuleId      *string                          `json:"oldPccRuleId,omitempty"`      // Used to identify the old PCC rule(s) to be removed by the SMF.
	ValidAnfTw        *common_data.DateTime            `json:"validAnfTw,omitempty"`        // Indicates the time window when the traffic influence data is valid for an AF.
	SupportedFeatures *common_data.SupportedFeatures   `json:"supportedFeatures,omitempty"` // Indicates the supported features of the AF for traffic influence.
}

// PfdDataForApp Contains the PFD data for an application identifier.
type PfdDataForAppTraffic struct {
	PfdId             string                         `json:"pfdId"`      // Identifier of the PFD.
	ExternalId        string                         `json:"externalId"` // Identifier of the external application.
	PfdContents       []PfdContent                   `json:"pfdContents"`
	AllowedUris       []common_data.Uri              `json:"allowedUris,omitempty"`       // List of URIs of the external application.
	CachingTime       *common_data.DateTime          `json:"cachingTime,omitempty"`       // Time until the PFD is valid for caching.
	SupportedFeatures *common_data.SupportedFeatures `json:"supportedFeatures,omitempty"` // Indicates the supported features of the PFD.
}

// PfdContent Contains the PFD content.
type PfdContentTraffic struct {
	FlowDescription string              `json:"flowDescription"`         // Represents a flow description, a string in the form of an IP flow description as defined in 3GPP TS 29.571 [2].
	AppId           *string             `json:"appId,omitempty"`         // Identifier of the application.
	AppInstanceId   *string             `json:"appInstanceId,omitempty"` // Identifier of the application instance.
	DnsServIpAddr   *common_data.IpAddr `json:"dnsServIpAddr,omitempty"` // DNS Server IP address.
	Fqdn            *common_data.Fqdn   `json:"fQDN,omitempty"`          // Fully Qualified Domain Name.
	TcpPort         *uint32             `json:"tcpPort,omitempty"`       // TCP port number.
	UdpPort         *uint32             `json:"udpPort,omitempty"`       // UDP port number.
	IpProto         *uint32             `json:"ipProto,omitempty"`       // IP protocol number.
	Direction       *FlowDirection      `json:"direction,omitempty"`     // Direction of the flow.
}

// TrafficInfluenceType Indicates the type of traffic influence.
// Possible values are:
// - UP_PATH_CHG
// - DNAI_CHANGE
// - ADD_DEL_FLOWS
type TrafficInfluenceType string

const (
	TrafficInfluenceTypeUpPathChg   TrafficInfluenceType = "UP_PATH_CHG"
	TrafficInfluenceTypeDnaiChange  TrafficInfluenceType = "DNAI_CHANGE"
	TrafficInfluenceTypeAddDelFlows TrafficInfluenceType = "ADD_DEL_FLOWS"
)

// UnmarshalJSON implements json.Unmarshaler for TrafficInfluenceType.
func (j *TrafficInfluenceType) UnmarshalJSON(b []byte) error {
	var v string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch v {
	case "UP_PATH_CHG":
		*j = TrafficInfluenceTypeUpPathChg
	case "DNAI_CHANGE":
		*j = TrafficInfluenceTypeDnaiChange
	case "ADD_DEL_FLOWS":
		*j = TrafficInfluenceTypeAddDelFlows
	default:
		// Allows for future extensions to the enumeration
		*j = TrafficInfluenceType(v)
	}
	return nil
}

// RouteInfo Represents a route information.
type RouteInfo struct {
	Ipv4Addr                *common_data.Ipv4Addr          `json:"ipv4Addr,omitempty"`                // IPv4 Address.
	Ipv6Addr                *common_data.Ipv6Addr          `json:"ipv6Addr,omitempty"`                // IPv6 Address.
	Fqdn                    *common_data.Fqdn              `json:"fqdn,omitempty"`                    // Fully Qualified Domain Name.
	PortNumber              *uint32                        `json:"portNumber,omitempty"`              // Port number.
	SourceTrafficRoute      *common_data.TrafficRoute      `json:"sourceTrafficRoute,omitempty"`      // Source traffic route.
	DestinationTrafficRoute *common_data.TrafficRoute      `json:"destinationTrafficRoute,omitempty"` // Destination traffic route.
	Dnais                   []common_data.Dnai             `json:"dnais,omitempty"`                   // List of DNAIs.
	UpfId                   *string                        `json:"upfId,omitempty"`                   // UPF identifier.
	PcfId                   *string                        `json:"pcfId,omitempty"`                   // PCF identifier.
	AmfId                   *string                        `json:"amfId,omitempty"`                   // AMF identifier.
	SmfId                   *string                        `json:"smfId,omitempty"`                   // SMF identifier.
	PduSessId               *string                        `json:"pduSessId,omitempty"`               // PDU Session ID.
	Dnn                     *common_data.Dnn               `json:"dnn,omitempty"`                     // DNN.
	Snssai                  *common_data.Snssai            `json:"snssai,omitempty"`                  // S-NSSAI.
	SupportedFeatures       *common_data.SupportedFeatures `json:"supportedFeatures,omitempty"`       // Indicates the supported features of the route information.
}

// FlowDirection Indicates the direction of the flow.
// Possible values are:
// - UP_LINK
// - DOWN_LINK
// - BI_DIRECTIONAL
type FlowDirection string

const (
	FlowDirectionUpLink        FlowDirection = "UP_LINK"
	FlowDirectionDownLink      FlowDirection = "DOWN_LINK"
	FlowDirectionBiDirectional FlowDirection = "BI_DIRECTIONAL"
)

// UnmarshalJSON implements json.Unmarshaler for FlowDirection.
func (j *FlowDirection) UnmarshalJSON(b []byte) error {
	var v string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch v {
	case "UP_LINK":
		*j = FlowDirectionUpLink
	case "DOWN_LINK":
		*j = FlowDirectionDownLink
	case "BI_DIRECTIONAL":
		*j = FlowDirectionBiDirectional
	default:
		// Allows for future extensions to the enumeration
		*j = FlowDirection(v)
	}
	return nil
}

// DataInd Indicates the type of data.
// Possible values are:
// - PFD: PFD data.
// - IPTV: IPTV configuration data.
// - BDT: BDT data.
// - SVC_PARAM: Service parameter data.
// - AM: AM influence data.
// - DNAI_EAS: DNAI EAS mapping data.
// - REQ_QOS: AF Requested QoS data for a UE or group of UE(s) not identified by UE address(es).
// - ECS: ECS Address data.
type DataInd string

const (
	DataIndPfd      DataInd = "PFD"
	DataIndIptv     DataInd = "IPTV"
	DataIndBdt      DataInd = "BDT"
	DataIndSvcParam DataInd = "SVC_PARAM"
	DataIndAm       DataInd = "AM"
	DataIndDnaiEas  DataInd = "DNAI_EAS"
	DataIndReqQos   DataInd = "REQ_QOS"
	DataIndEcs      DataInd = "ECS"
)

// UnmarshalJSON implements json.Unmarshaler for DataInd.
func (j *DataInd) UnmarshalJSON(b []byte) error {
	var v string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch v {
	case "PFD":
		*j = DataIndPfd
	case "IPTV":
		*j = DataIndIptv
	case "BDT":
		*j = DataIndBdt
	case "SVC_PARAM":
		*j = DataIndSvcParam
	case "AM":
		*j = DataIndAm
	case "DNAI_EAS":
		*j = DataIndDnaiEas
	case "REQ_QOS":
		*j = DataIndReqQos
	case "ECS":
		*j = DataIndEcs
	default:
		// Allows for future extensions to the enumeration
		*j = DataInd(v)
	}
	return nil
}

// CorrelationType Indicates that a common DNAI or common EAS should be selected.
type CorrelationType string

const (
	CorrelationTypeCommonDnai CorrelationType = "COMMON_DNAI"
	CorrelationTypeCommonEas  CorrelationType = "COMMON_EAS"
)

// UnmarshalJSON implements json.Unmarshaler for CorrelationType.
func (j *CorrelationType) UnmarshalJSON(b []byte) error {
	var v string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch v {
	case "COMMON_DNAI":
		*j = CorrelationTypeCommonDnai
	case "COMMON_EAS":
		*j = CorrelationTypeCommonEas
	default:
		// Allows for future extensions to the enumeration
		*j = CorrelationType(v)
	}
	return nil
}
