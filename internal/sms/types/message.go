package types

import (
	"fmt"
	"time"
	"unicode/utf8"
)

const (
	MessageCountForTemplatePerDay = "MESSAGE_COUNT_FOR_TEMPLATE_PER_DAY"
	MessageCountForMobilePerDay   = "MESSAGE_COUNT_FOR_MOBILE_PER_DAY"
	TimeIntervalForMobilePerDay   = "TIME_INTERVAL_FOR_MOBILE_PER_DAY"
)

// ProviderType defines an enumerated type for different cloud service providers.
type ProviderType string

// defines a group of constants for cloud service providers.
const (
	ProviderTypeAliyun ProviderType = "aliyun"
	ProviderTypeDummy  ProviderType = "dummy"
)

// History statuses written to sms_history.
const (
	StatusPending = "PENDING"
	StatusSuccess = "SUCCESS"
	StatusFailed  = "FAILED"
	ErrorStatus   = "ERROR"

	// ReportStatusDelivered and ReportStatusUndelivered are normalized
	// delivery-report states derived from provider callbacks.
	ReportStatusDelivered   = "DELIVERED"
	ReportStatusUndelivered = "UNDELIVERED"
)

// Message types delivered by the gateway.
const (
	MessageTypeSMS  = "SMS"
	MessageTypeMMS  = "MMS"
	MessageTypeAIM  = "AIM"
	MessageTypeText = "TEXT"
)

// Template and scene lifecycle states.
const (
	TemplateStatusActive   = "ACTIVE"
	TemplateStatusDisabled = "DISABLED"
	SceneStatusActive      = "ACTIVE"
	SceneStatusDisabled    = "DISABLED"
)

// SceneAppGateway is the application identifier used by the gateway. The
// batch service uses the same value when it requests an ext code.
const SceneAppGateway = "MONSTER_GATEWAY"

const (
	// LimitLeftTime is the lifetime of all rate-limit counters.
	LimitLeftTime = time.Hour * 24

	// CodeTTL is how long a verification code stays valid.
	CodeTTL = 5 * time.Minute

	// MaxVerifyAttempts caps wrong guesses per issued code before it is burnt.
	MaxVerifyAttempts = 5
)

const (
	VerificationMessage = "VERIFICATION_MESSAGE"
	CommonMessage       = "COMMON_MESSAGE"
)

// TemplateMsgRequest defines a template message request for kafka queue.
type TemplateMsgRequest struct {
	PhoneNumber        string   `json:"phoneNumber"`
	SendTime           string   `json:"sendTime"`
	Content            string   `json:"content"`
	SignName           string   `json:"signName"`
	DestCode           string   `json:"destCode"`
	SequenceId         int64    `json:"sequenceId"`
	RequestId          string   `json:"requestId"`
	TemplateID         int64    `json:"templateId"`
	TemplateCode       string   `json:"templateCode"`
	Providers          []string `json:"providers"`
	Provider           string   `json:"provider"`
	ExtCode            int64    `json:"extCode"`
	Brand              string   `json:"brand"`
	MarketingProgramID int      `json:"marketingProgramId"`
	DemanderID         int64    `json:"demanderId"`
	MessageType        string   `json:"messageType"`
	Region             string   `json:"region"`
	Parts              int      `json:"parts"`
}

// UplinkMsgRequest defines an uplink message request for kafka queue.
type UplinkMsgRequest struct {
	PhoneNumber string `json:"phoneNumber"`
	SendTime    string `json:"sendTime"`
	Content     string `json:"content"`
	SignName    string `json:"signName"`
	DestCode    string `json:"destCode"`
	SequenceId  int64  `json:"sequenceId"`
	RequestId   string `json:"requestId"`
}

// WrapperTemplateCount  is used to build the key name in Redis.
func WrapperTemplateCount(templateCode string) string {
	return fmt.Sprintf("%s%s%s", TemplateCount, DELIMITER, templateCode)
}

// WrapperTemplate  is used to build the key name in Redis.
func WrapperTemplate(templateCode string) string {
	return fmt.Sprintf("%s%s%s", TemplateM, DELIMITER, templateCode)
}

const (
	TimeInterval = "TIME_INTERVAL"

	TemplateCfg = "TEMPLATE_CONFIGURATION"

	TemplateCount = "TEMPLATE_COUNT"

	TemplateTypeVerificationCode = "TEMPLATE_TYPE_VERIFICATION_CODE"
)

const (
	MobileCount = "MOBILE_COUNT"

	DELIMITER = ":"

	TemplateM = "TEMPLATE_M"
)

// WrapperMobileCount  is used to build the key name in Redis.
func WrapperMobileCount(templateCode, mobile string) string {
	return fmt.Sprintf("%s%s%s%s%s", MobileCount, DELIMITER, templateCode, DELIMITER, mobile)
}

// WrapperTimeInterval  is used to build the key name in Redis.
func WrapperTimeInterval(templateCode, mobile string) string {
	return fmt.Sprintf("%s%s%s%s%s", TimeInterval, DELIMITER, templateCode, DELIMITER, mobile)
}

func WrapperTemplateCfg(templateCode string) string {
	return fmt.Sprintf("%s%s%s", TemplateCfg, DELIMITER, templateCode)
}

// WrapperCode  is used to build the key name in Redis.
func WrapperCode(templateCode, mobile string) string {
	return fmt.Sprintf("%s%s%s%s%s", TemplateTypeVerificationCode, DELIMITER, templateCode, DELIMITER, mobile)
}

// MessageParts returns the billable number of SMS segments for content.
// A single segment carries up to 70 characters; longer messages are split
// into 67-character segments.
func MessageParts(content string) int {
	length := utf8.RuneCountInString(content)
	if length <= 70 {
		return 1
	}
	return (length + 66) / 67
}
