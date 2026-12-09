//go:build ignore

/* Options:
Date: 2026-12-03 10:15:04
Version: 10.20
Tip: To override a DTO option, remove "//" prefix before updating
BaseUrl: http://localhost:49429

//GlobalNamespace:
//MakePropertiesOptional: False
//AddServiceStackTypes: True
//AddResponseStatus: False
//AddImplicitVersion:
//AddDescriptionAsComments: True
//IncludeTypes:
//ExcludeTypes:
//DefaultImports:
*/

package dtos

import (
	ss "github.com/ServiceStack/servicestack-go"
	"time"
)

// @DataContract
type EmailProvider string

const (
	EmailProviderSmtp               EmailProvider = "Smtp"
	EmailProviderSendGrid                         = "SendGrid"
	EmailProviderMailGun                          = "MailGun"
	EmailProviderAwsSes                           = "AwsSes"
	EmailProviderFake                             = "Fake"
	EmailProviderAzureCommunication               = "AzureCommunication"
)

type EmailIntegrationRequest struct {
	IntegrationId   *string       `json:"integrationId,omitempty"`
	Provider        EmailProvider `json:"provider,omitempty"`
	IntegrationName string        `json:"integrationName"`
	IsEnabled       bool          `json:"isEnabled,omitempty"`
	EmailAddress    string        `json:"emailAddress"`
	EmailSenderName *string       `json:"emailSenderName,omitempty"`
}

type SmtpPorts string

const (
	SmtpPortsDefault  SmtpPorts = "Default"
	SmtpPortsSsl                = "Ssl"
	SmtpPortsTls                = "Tls"
	SmtpPortsFallback           = "Fallback"
)

type SmtpEmailIntegrationRequest struct {
	EmailIntegrationRequest
	Provider EmailProvider `json:"provider,omitempty"`
	Domain   string        `json:"domain"`
	Port     SmtpPorts     `json:"port,omitempty"`
	UserName string        `json:"userName"`
	Password string        `json:"password"`
}

type CloudAuthMode string

const (
	CloudAuthModeAccessKey        CloudAuthMode = "AccessKey"
	CloudAuthModeKeyless                        = "Keyless"
	CloudAuthModeCrossAccountRole               = "CrossAccountRole"
)

type AwsSesEmailIntegrationRequest struct {
	EmailIntegrationRequest
	Provider EmailProvider `json:"provider,omitempty"`
	/** @description Keyless (the default when omitted; no stored secret), CrossAccountRole (no stored secret; the install must run on AWS) or AccessKey (a stored IAM access key, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret), CrossAccountRole (no stored secret; the install must run on AWS) or AccessKey (a stored IAM access key, less secure).")
	AuthMode         *CloudAuthMode `json:"authMode,omitempty"`
	AwsRegion        string         `json:"awsRegion"`
	EmailIdentityArn string         `json:"emailIdentityArn"`
	ConfigurationSet *string        `json:"configurationSet,omitempty"`
	/** @description Keyless: the ARN of the role that trusts this integration's Norbix token. CrossAccountRole: the ARN of the role that trusts this install's AWS account. */
	// @ApiMember(Description="Keyless: the ARN of the role that trusts this integration's Norbix token. CrossAccountRole: the ARN of the role that trusts this install's AWS account.")
	RoleArn *string `json:"roleArn,omitempty"`
	/** @description CrossAccountRole: this Norbix account's id (the role's trust names it as sts:ExternalId). Any other value is refused. */
	// @ApiMember(Description="CrossAccountRole: this Norbix account's id (the role's trust names it as sts:ExternalId). Any other value is refused.")
	ExternalId *string `json:"externalId,omitempty"`
	/** @description AccessKey: the IAM access key id. */
	// @ApiMember(Description="AccessKey: the IAM access key id.")
	AccessKey *string `json:"accessKey,omitempty"`
	/** @description AccessKey: the IAM secret access key. */
	// @ApiMember(Description="AccessKey: the IAM secret access key.")
	SecretKey *string `json:"secretKey,omitempty"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk         *bool   `json:"acceptKeyRisk,omitempty"`
	DeliveryEventsEnabled *bool   `json:"deliveryEventsEnabled,omitempty"`
	SnsTopicArn           *string `json:"snsTopicArn,omitempty"`
	/** @description The SQS queue URL (https://sqs.<region>.amazonaws.com/<account>/<name>) the configuration set's SNS topic delivers to. Norbix polls it with this integration's credentials. Requires ConfigurationSet. */
	// @ApiMember(Description="The SQS queue URL (https://sqs.<region>.amazonaws.com/<account>/<name>) the configuration set's SNS topic delivers to. Norbix polls it with this integration's credentials. Requires ConfigurationSet.")
	DeliveryEventsQueueUrl *string `json:"deliveryEventsQueueUrl,omitempty"`
}

type SendGridEmailIntegrationRequest struct {
	EmailIntegrationRequest
	Provider              EmailProvider `json:"provider,omitempty"`
	ApiKey                string        `json:"apiKey"`
	DeliveryEventsEnabled *bool         `json:"deliveryEventsEnabled,omitempty"`
	EventWebhookPublicKey *string       `json:"eventWebhookPublicKey,omitempty"`
}

type MailGunRegion string

const (
	MailGunRegionUs MailGunRegion = "Us"
	MailGunRegionEu               = "Eu"
)

type MailGunEmailIntegrationRequest struct {
	EmailIntegrationRequest
	Provider          EmailProvider `json:"provider,omitempty"`
	Domain            string        `json:"domain"`
	ApiKey            string        `json:"apiKey"`
	WebhookSigningKey string        `json:"webhookSigningKey"`
	Region            MailGunRegion `json:"region,omitempty"`
}

type AzureCommunicationEmailIntegrationRequest struct {
	EmailIntegrationRequest
	Provider              EmailProvider  `json:"provider,omitempty"`
	AuthMode              *CloudAuthMode `json:"authMode,omitempty"`
	Endpoint              string         `json:"endpoint"`
	TenantId              *string        `json:"tenantId,omitempty"`
	ClientId              *string        `json:"clientId,omitempty"`
	AcceptKeyRisk         *bool          `json:"acceptKeyRisk,omitempty"`
	AccessKey             string         `json:"accessKey"`
	DeliveryEventsEnabled *bool          `json:"deliveryEventsEnabled,omitempty"`
	EventGridKey          *string        `json:"eventGridKey,omitempty"`
}

type FakeEmailIntegrationRequest struct {
	EmailIntegrationRequest
	Provider EmailProvider `json:"provider,omitempty"`
}

type EmailCampaignRecipientsSourceTypes string

const (
	EmailCampaignRecipientsSourceTypesAllUsers       EmailCampaignRecipientsSourceTypes = "AllUsers"
	EmailCampaignRecipientsSourceTypesSpecifiedUsers                                    = "SpecifiedUsers"
	EmailCampaignRecipientsSourceTypesAccountUsers                                      = "AccountUsers"
	EmailCampaignRecipientsSourceTypesEmail                                             = "Email"
	EmailCampaignRecipientsSourceTypesCollection                                        = "Collection"
	EmailCampaignRecipientsSourceTypesTriggerSubject                                    = "TriggerSubject"
)

type TokenMappingResolverType string

const (
	TokenMappingResolverTypeNotSet            TokenMappingResolverType = "NotSet"
	TokenMappingResolverTypeCustom                                     = "Custom"
	TokenMappingResolverTypeProject                                    = "Project"
	TokenMappingResolverTypeProjectSocials                             = "ProjectSocials"
	TokenMappingResolverTypeInitiator                                  = "Initiator"
	TokenMappingResolverTypeRecipient                                  = "Recipient"
	TokenMappingResolverTypeSchemaRecord                               = "SchemaRecord"
	TokenMappingResolverTypeTargetUser                                 = "TargetUser"
	TokenMappingResolverTypeTagDefinitions                             = "TagDefinitions"
	TokenMappingResolverTypeEmailSignatures                            = "EmailSignatures"
	TokenMappingResolverTypeCampaign                                   = "Campaign"
	TokenMappingResolverTypeTemplate                                   = "Template"
	TokenMappingResolverTypeEmailFooters                               = "EmailFooters"
	TokenMappingResolverTypeOld                                        = "Old"
	TokenMappingResolverTypeNew                                        = "New"
	TokenMappingResolverTypeRequestInput                               = "RequestInput"
	TokenMappingResolverTypeIntegrationConfig                          = "IntegrationConfig"
	TokenMappingResolverTypeIntegrationSecret                          = "IntegrationSecret"
	TokenMappingResolverTypeStepOutput                                 = "StepOutput"
)

type SecretValueFormat string

const (
	SecretValueFormatRaw      SecretValueFormat = "Raw"
	SecretValueFormatBearer                     = "Bearer"
	SecretValueFormatBasic                      = "Basic"
	SecretValueFormatPrefixed                   = "Prefixed"
)

// @DataContract
type TokenMappingDto struct {
	// @DataMember
	Key string `json:"key"`
	// @DataMember
	Value string `json:"value"`
	// @DataMember
	Resolver TokenMappingResolverType `json:"resolver,omitempty"`
	// @DataMember
	SecretKeys []string `json:"secretKeys,omitempty"`
	// @DataMember
	SecretFormat *SecretValueFormat `json:"secretFormat,omitempty"`
}

type EmailCampaignRequest struct {
	Source                  EmailCampaignRecipientsSourceTypes `json:"source,omitempty"`
	TemplateId              string                             `json:"templateId"`
	IntegrationId           *string                            `json:"integrationId,omitempty"`
	ValidationIntegrationId *string                            `json:"validationIntegrationId,omitempty"`
	Language                *string                            `json:"language,omitempty"`
	InitiatorId             *string                            `json:"initiatorId,omitempty"`
	Notes                   *string                            `json:"notes,omitempty"`
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens,omitempty"`
	// @DataMember
	CampaignTime *int64 `json:"campaignTime,omitempty"`
	// @DataMember
	Attachments []string `json:"attachments,omitempty"`
}

type EmailToAllUsersDeliverySettingsRequest struct {
	EmailCampaignRequest
	Source     EmailCampaignRecipientsSourceTypes `json:"source,omitempty"`
	RolesNames []string                           `json:"rolesNames,omitempty"`
	UserTags   []string                           `json:"userTags,omitempty"`
}

type EmailToAccountUsersDeliverySettingsRequest struct {
	EmailCampaignRequest
	Source              EmailCampaignRecipientsSourceTypes `json:"source,omitempty"`
	UserRecipients      []string                           `json:"userRecipients"`
	UserCc              []string                           `json:"userCc,omitempty"`
	UserBcc             []string                           `json:"userBcc,omitempty"`
	SingleEmailStrategy bool                               `json:"singleEmailStrategy,omitempty"`
}

type CollectionEmailCampaignRecipientField string

const (
	CollectionEmailCampaignRecipientFieldUser  CollectionEmailCampaignRecipientField = "User"
	CollectionEmailCampaignRecipientFieldEmail                                       = "Email"
)

type EmailToCollectionRecordsDeliverySettingsRequest struct {
	EmailCampaignRequest
	Source     EmailCampaignRecipientsSourceTypes    `json:"source,omitempty"`
	Fields     []string                              `json:"fields"`
	SchemaName string                                `json:"schemaName"`
	FieldType  CollectionEmailCampaignRecipientField `json:"fieldType,omitempty"`
	RoleNames  []string                              `json:"roleNames,omitempty"`
	Languages  []string                              `json:"languages,omitempty"`
}

type EmailToEmailsDeliverySettingsRequest struct {
	EmailCampaignRequest
	Source              EmailCampaignRecipientsSourceTypes `json:"source,omitempty"`
	Recipients          []string                           `json:"recipients"`
	RecipientsCc        []string                           `json:"recipientsCc,omitempty"`
	RecipientsBcc       []string                           `json:"recipientsBcc,omitempty"`
	SingleEmailStrategy bool                               `json:"singleEmailStrategy,omitempty"`
}

type EmailToUsersDeliverySettingsRequest struct {
	EmailCampaignRequest
	Source              EmailCampaignRecipientsSourceTypes `json:"source,omitempty"`
	UserRecipients      []string                           `json:"userRecipients"`
	UserCc              []string                           `json:"userCc,omitempty"`
	UserBcc             []string                           `json:"userBcc,omitempty"`
	SingleEmailStrategy bool                               `json:"singleEmailStrategy,omitempty"`
}

type TriggerType string

const (
	TriggerTypeMembership TriggerType = "Membership"
	TriggerTypeSchema                 = "Schema"
	TriggerTypeFiles                  = "Files"
	TriggerTypePayments               = "Payments"
	TriggerTypeAi                     = "Ai"
)

type TriggerActionType string

const (
	TriggerActionTypeCode        TriggerActionType = "Code"
	TriggerActionTypePush                          = "Push"
	TriggerActionTypeSms                           = "Sms"
	TriggerActionTypeEmail                         = "Email"
	TriggerActionTypeWebhookCall                   = "WebhookCall"
	TriggerActionTypeSseCall                       = "SseCall"
	TriggerActionTypeMarketplace                   = "Marketplace"
	TriggerActionTypeWorkflow                      = "Workflow"
)

// @DataContract
type TriggerActionDto struct {
	// @DataMember
	Type TriggerActionType `json:"type,omitempty"`
	// @DataMember
	IntegrationId *string `json:"integrationId,omitempty"`
}

type SaveTriggerRequest struct {
	Type                TriggerType `json:"type,omitempty"`
	TriggerId           *string     `json:"triggerId,omitempty"`
	Name                string      `json:"name"`
	Description         *string     `json:"description,omitempty"`
	IsEnabled           bool        `json:"isEnabled,omitempty"`
	PreExecuteCode      *string     `json:"preExecuteCode,omitempty"`
	Action              interface{} `json:"action"`
	ExecutionIdentityId *string     `json:"executionIdentityId,omitempty"`
}

type MembershipTriggerType string

const (
	MembershipTriggerTypeOnRegistered  MembershipTriggerType = "OnRegistered"
	MembershipTriggerTypeOnInvited                           = "OnInvited"
	MembershipTriggerTypeOnVerified                          = "OnVerified"
	MembershipTriggerTypeOnUpdated                           = "OnUpdated"
	MembershipTriggerTypeOnDeleted                           = "OnDeleted"
	MembershipTriggerTypeOnBlocked                           = "OnBlocked"
	MembershipTriggerTypeOnReactivated                       = "OnReactivated"
	MembershipTriggerTypeOnUserCreated                       = "OnUserCreated"
)

type MembershipTriggerRequest struct {
	SaveTriggerRequest
	Type TriggerType           `json:"type,omitempty"`
	When MembershipTriggerType `json:"when,omitempty"`
}

type SchemaTriggerType string

const (
	SchemaTriggerTypeOnInserted     SchemaTriggerType = "OnInserted"
	SchemaTriggerTypeOnDeleted                        = "OnDeleted"
	SchemaTriggerTypeOnUpdated                        = "OnUpdated"
	SchemaTriggerTypeOnInsertedMany                   = "OnInsertedMany"
	SchemaTriggerTypeOnUpdatedMany                    = "OnUpdatedMany"
	SchemaTriggerTypeOnDeletedMany                    = "OnDeletedMany"
)

type SchemaTriggerRequest struct {
	SaveTriggerRequest
	Type              TriggerType       `json:"type,omitempty"`
	SchemaId          string            `json:"schemaId"`
	When              SchemaTriggerType `json:"when,omitempty"`
	ConfigurationCode *string           `json:"configurationCode,omitempty"`
}

type FilesTriggerType string

const (
	FilesTriggerTypeOnFileUploaded FilesTriggerType = "OnFileUploaded"
	FilesTriggerTypeOnFileDeleted                   = "OnFileDeleted"
)

type FilesTriggerRequest struct {
	SaveTriggerRequest
	Type   TriggerType      `json:"type,omitempty"`
	When   FilesTriggerType `json:"when,omitempty"`
	Folder *string          `json:"folder,omitempty"`
}

type PaymentTriggerType string

const (
	PaymentTriggerTypeOnOrderCreated        PaymentTriggerType = "OnOrderCreated"
	PaymentTriggerTypeOnOrderPaid                              = "OnOrderPaid"
	PaymentTriggerTypeOnWebhookCallReceived                    = "OnWebhookCallReceived"
	PaymentTriggerTypeOnOrderPaymentChanged                    = "OnOrderPaymentChanged"
)

type PaymentTriggerRequest struct {
	SaveTriggerRequest
	Type         TriggerType        `json:"type,omitempty"`
	When         PaymentTriggerType `json:"when,omitempty"`
	Integrations []string           `json:"integrations,omitempty"`
	Events       []string           `json:"events,omitempty"`
}

type DatabaseProvider string

const (
	DatabaseProviderMongoDbConnectionString         DatabaseProvider = "MongoDbConnectionString"
	DatabaseProviderCodeMashMongoDbAtlasFlexManaged                  = "CodeMashMongoDbAtlasFlexManaged"
)

type DatabaseIntegrationRequest struct {
	IntegrationId   *string          `json:"integrationId,omitempty"`
	Provider        DatabaseProvider `json:"provider,omitempty"`
	IntegrationName string           `json:"integrationName"`
	IsEnabled       bool             `json:"isEnabled,omitempty"`
}

type MongoDbConnectionStringDatabaseIntegrationRequest struct {
	DatabaseIntegrationRequest
	Provider         DatabaseProvider `json:"provider,omitempty"`
	DatabaseName     *string          `json:"databaseName,omitempty"`
	AuthMode         *CloudAuthMode   `json:"authMode,omitempty"`
	Audience         *string          `json:"audience,omitempty"`
	ConnectionString string           `json:"connectionString"`
}

type MongoDbAtlasFlexManagedDatabaseIntegrationRequest struct {
	DatabaseIntegrationRequest
	Provider           DatabaseProvider `json:"provider,omitempty"`
	NorbixRegionCode   string           `json:"norbixRegionCode"`
	FlexClusterId      *string          `json:"flexClusterId,omitempty"`
	ClusterDisplayName *string          `json:"clusterDisplayName,omitempty"`
}

type FileProvider string

const (
	FileProviderLocal              FileProvider = "Local"
	FileProviderAwsS3                           = "AwsS3"
	FileProviderAzureBlobStorage                = "AzureBlobStorage"
	FileProviderGoogleCloudStorage              = "GoogleCloudStorage"
	FileProviderFtp                             = "Ftp"
	FileProviderAppleICloud                     = "AppleICloud"
	FileProviderDropBox                         = "DropBox"
	FileProviderGoogleDrive                     = "GoogleDrive"
)

type FilesIntegrationRequest struct {
	IntegrationId   *string      `json:"integrationId,omitempty"`
	Provider        FileProvider `json:"provider,omitempty"`
	IntegrationName string       `json:"integrationName"`
	IsEnabled       bool         `json:"isEnabled,omitempty"`
}

type GoogleDriveFilesIntegrationRequest struct {
	FilesIntegrationRequest
	Provider              FileProvider `json:"provider,omitempty"`
	RootFolderId          *string      `json:"rootFolderId,omitempty"`
	ServiceAccountJsonKey string       `json:"serviceAccountJsonKey"`
}

type FtpFilesIntegrationRequest struct {
	FilesIntegrationRequest
	Provider FileProvider `json:"provider,omitempty"`
	Host     string       `json:"host"`
	Port     int          `json:"port,omitempty"`
	RootPath *string      `json:"rootPath,omitempty"`
	UseSsl   bool         `json:"useSsl,omitempty"`
	Username string       `json:"username"`
	Password string       `json:"password"`
}

type DropBoxFilesIntegrationRequest struct {
	FilesIntegrationRequest
	Provider    FileProvider `json:"provider,omitempty"`
	RootPath    *string      `json:"rootPath,omitempty"`
	AccessToken string       `json:"accessToken"`
}

type AppleICloudFilesIntegrationRequest struct {
	FilesIntegrationRequest
	Provider            FileProvider `json:"provider,omitempty"`
	ContainerIdentifier string       `json:"containerIdentifier"`
	RelativePath        *string      `json:"relativePath,omitempty"`
	KeyId               string       `json:"keyId"`
	TeamId              string       `json:"teamId"`
	BundleId            string       `json:"bundleId"`
	P8PrivateKey        string       `json:"p8PrivateKey"`
}

type AwsS3FilesIntegrationRequest struct {
	FilesIntegrationRequest
	Provider FileProvider `json:"provider,omitempty"`
	/** @description Keyless (the default when omitted; no stored secret), CrossAccountRole (no stored secret; the install must run on AWS) or AccessKey (a stored IAM access key, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret), CrossAccountRole (no stored secret; the install must run on AWS) or AccessKey (a stored IAM access key, less secure).")
	AuthMode   *CloudAuthMode `json:"authMode,omitempty"`
	BucketName string         `json:"bucketName"`
	Region     string         `json:"region"`
	/** @description Keyless: the ARN of the role that trusts this integration's Norbix token (arn:aws:iam::<account>:role/<name>). CrossAccountRole: the ARN of the role that trusts this install's AWS account. */
	// @ApiMember(Description="Keyless: the ARN of the role that trusts this integration's Norbix token (arn:aws:iam::<account>:role/<name>). CrossAccountRole: the ARN of the role that trusts this install's AWS account.")
	RoleArn *string `json:"roleArn,omitempty"`
	/** @description CrossAccountRole: this Norbix account's id (the role's trust names it as sts:ExternalId). Any other value is refused. */
	// @ApiMember(Description="CrossAccountRole: this Norbix account's id (the role's trust names it as sts:ExternalId). Any other value is refused.")
	ExternalId *string `json:"externalId,omitempty"`
	/** @description AccessKey: the IAM access key id. */
	// @ApiMember(Description="AccessKey: the IAM access key id.")
	AccessKey *string `json:"accessKey,omitempty"`
	/** @description AccessKey: the IAM secret access key. */
	// @ApiMember(Description="AccessKey: the IAM secret access key.")
	SecretKey *string `json:"secretKey,omitempty"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk *bool `json:"acceptKeyRisk,omitempty"`
}

type GoogleCloudFilesIntegrationRequest struct {
	FilesIntegrationRequest
	Provider FileProvider `json:"provider,omitempty"`
	/** @description Keyless (the default when omitted; no stored secret) or AccessKey (a stored service-account JSON key, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret) or AccessKey (a stored service-account JSON key, less secure).")
	AuthMode *CloudAuthMode `json:"authMode,omitempty"`
	/** @description The Cloud Storage bucket. */
	// @ApiMember(Description="The Cloud Storage bucket.")
	BucketName string `json:"bucketName"`
	/** @description Keyless: the Google Cloud project NUMBER (digits) that holds the workload identity pool. */
	// @ApiMember(Description="Keyless: the Google Cloud project NUMBER (digits) that holds the workload identity pool.")
	ProjectNumber *string `json:"projectNumber,omitempty"`
	/** @description Keyless: the workload identity pool id (4–32 lowercase letters, digits and hyphens). */
	// @ApiMember(Description="Keyless: the workload identity pool id (4–32 lowercase letters, digits and hyphens).")
	PoolId *string `json:"poolId,omitempty"`
	/** @description Keyless: the workload identity pool provider id (4–32 lowercase letters, digits and hyphens). */
	// @ApiMember(Description="Keyless: the workload identity pool provider id (4–32 lowercase letters, digits and hyphens).")
	ProviderId *string `json:"providerId,omitempty"`
	/** @description Keyless: the email of the service account Norbix acts as (…@<project>.iam.gserviceaccount.com). */
	// @ApiMember(Description="Keyless: the email of the service account Norbix acts as (…@<project>.iam.gserviceaccount.com).")
	ServiceAccountEmail *string `json:"serviceAccountEmail,omitempty"`
	/** @description AccessKey: the service-account JSON key. */
	// @ApiMember(Description="AccessKey: the service-account JSON key.")
	ServiceAccountJsonKey *string `json:"serviceAccountJsonKey,omitempty"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk *bool `json:"acceptKeyRisk,omitempty"`
}

type AzureBlobFilesIntegrationRequest struct {
	FilesIntegrationRequest
	Provider FileProvider `json:"provider,omitempty"`
	/** @description Keyless (the default when omitted; no stored secret) or AccessKey (a stored connection string, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret) or AccessKey (a stored connection string, less secure).")
	AuthMode *CloudAuthMode `json:"authMode,omitempty"`
	/** @description The container. */
	// @ApiMember(Description="The container.")
	BlobName string `json:"blobName"`
	/** @description Keyless: the storage account name (3–24 lowercase letters and digits). */
	// @ApiMember(Description="Keyless: the storage account name (3–24 lowercase letters and digits).")
	StorageAccount *string `json:"storageAccount,omitempty"`
	/** @description Keyless: the Entra tenant id of the managed identity. */
	// @ApiMember(Description="Keyless: the Entra tenant id of the managed identity.")
	TenantId *string `json:"tenantId,omitempty"`
	/** @description Keyless: the managed identity's client id. */
	// @ApiMember(Description="Keyless: the managed identity's client id.")
	ClientId *string `json:"clientId,omitempty"`
	/** @description AccessKey: the storage account connection string. */
	// @ApiMember(Description="AccessKey: the storage account connection string.")
	ConnectionString string `json:"connectionString"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk *bool `json:"acceptKeyRisk,omitempty"`
}

type LocalFilesIntegrationRequest struct {
	FilesIntegrationRequest
	Provider FileProvider `json:"provider,omitempty"`
	RootPath *string      `json:"rootPath,omitempty"`
}

type LoggingProvider string

const (
	LoggingProviderConsole          LoggingProvider = "Console"
	LoggingProviderNorbixLogging                    = "NorbixLogging"
	LoggingProviderDataDog                          = "DataDog"
	LoggingProviderNewRelic                         = "NewRelic"
	LoggingProviderSentry                           = "Sentry"
	LoggingProviderGrafanaLoki                      = "GrafanaLoki"
	LoggingProviderAxiom                            = "Axiom"
	LoggingProviderElasticCloud                     = "ElasticCloud"
	LoggingProviderAWSCloudWatch                    = "AWSCloudWatch"
	LoggingProviderGCPCloudLogging                  = "GCPCloudLogging"
	LoggingProviderAzureMonitorLogs                 = "AzureMonitorLogs"
	LoggingProviderGenericHttp                      = "GenericHttp"
	LoggingProviderKafka                            = "Kafka"
	LoggingProviderAMQP                             = "AMQP"
	LoggingProviderPrometheus                       = "Prometheus"
	LoggingProviderAzureOTel                        = "AzureOTel"
	LoggingProviderSplunk                           = "Splunk"
	LoggingProviderElasticSearch                    = "ElasticSearch"
	LoggingProviderKibana                           = "Kibana"
	LoggingProviderLocalFile                        = "LocalFile"
	LoggingProviderAWSS3                            = "AWSS3"
	LoggingProviderAWSKinesis                       = "AWSKinesis"
	LoggingProviderMongoDB                          = "MongoDB"
	LoggingProviderInternalKafka                    = "InternalKafka"
)

type LoggingIntegrationRequest struct {
	IntegrationId   *string         `json:"integrationId,omitempty"`
	Provider        LoggingProvider `json:"provider,omitempty"`
	IntegrationName string          `json:"integrationName"`
	IsEnabled       bool            `json:"isEnabled,omitempty"`
}

type AmqpLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider    LoggingProvider `json:"provider,omitempty"`
	Host        string          `json:"host"`
	Port        int             `json:"port,omitempty"`
	VirtualHost string          `json:"virtualHost"`
	Exchange    string          `json:"exchange"`
	RoutingKey  string          `json:"routingKey"`
	Username    string          `json:"username"`
	Password    string          `json:"password"`
}

type AwsKinesisLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider   LoggingProvider `json:"provider,omitempty"`
	StreamName string          `json:"streamName"`
	Region     string          `json:"region"`
	AccessKey  string          `json:"accessKey"`
	SecretKey  string          `json:"secretKey"`
}

type AwsS3LoggingIntegrationType string

const (
	AwsS3LoggingIntegrationTypeIam              AwsS3LoggingIntegrationType = "Iam"
	AwsS3LoggingIntegrationTypeCrossAccountRole                             = "CrossAccountRole"
	AwsS3LoggingIntegrationTypeKeyless                                      = "Keyless"
)

type AwsS3LoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider        LoggingProvider             `json:"provider,omitempty"`
	IntegrationType AwsS3LoggingIntegrationType `json:"integrationType,omitempty"`
	BucketName      string                      `json:"bucketName"`
	Region          string                      `json:"region"`
	RoleArn         *string                     `json:"roleArn,omitempty"`
	ExternalId      *string                     `json:"externalId,omitempty"`
	AccessKey       *string                     `json:"accessKey,omitempty"`
	SecretKey       *string                     `json:"secretKey,omitempty"`
}

type NewRelicLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider    LoggingProvider `json:"provider,omitempty"`
	Region      string          `json:"region"`
	ServiceName string          `json:"serviceName"`
	ApiKey      string          `json:"apiKey"`
}

type MongoDbLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider         LoggingProvider `json:"provider,omitempty"`
	DatabaseName     *string         `json:"databaseName,omitempty"`
	ConnectionString string          `json:"connectionString"`
}

type KafkaLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider         LoggingProvider `json:"provider,omitempty"`
	BootstrapServers string          `json:"bootstrapServers"`
	Topic            string          `json:"topic"`
	SecurityProtocol *string         `json:"securityProtocol,omitempty"`
	SaslUsername     *string         `json:"saslUsername,omitempty"`
	SaslPassword     *string         `json:"saslPassword,omitempty"`
}

type PrometheusLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider    LoggingProvider `json:"provider,omitempty"`
	EndpointUrl string          `json:"endpointUrl"`
	JobName     *string         `json:"jobName,omitempty"`
	BearerToken *string         `json:"bearerToken,omitempty"`
}

type DataDogLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider LoggingProvider `json:"provider,omitempty"`
	/** @description The Datadog site of your account, one of: datadoghq.com, us3.datadoghq.com, us5.datadoghq.com, datadoghq.eu, ap1.datadoghq.com, ap2.datadoghq.com, ddog-gov.com (DataDogSites.All). */
	// @ApiMember(Description="The Datadog site of your account, one of: datadoghq.com, us3.datadoghq.com, us5.datadoghq.com, datadoghq.eu, ap1.datadoghq.com, ap2.datadoghq.com, ddog-gov.com (DataDogSites.All).", IsRequired=true)
	Site string `json:"site"`
	/** @description The Datadog service tag of the forwarded logs. Optional: empty = the project id (pr_…). The env tag is not asked: it is the Norbix environment of the entry, lower-cased (prod, test, …). */
	// @ApiMember(Description="The Datadog service tag of the forwarded logs. Optional: empty = the project id (pr_…). The env tag is not asked: it is the Norbix environment of the entry, lower-cased (prod, test, …).")
	ServiceName *string `json:"serviceName,omitempty"`
	ApiKey      string  `json:"apiKey"`
}

type InternalKafkaLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider         LoggingProvider `json:"provider,omitempty"`
	BootstrapServers string          `json:"bootstrapServers"`
	Topic            string          `json:"topic"`
	SecurityProtocol *string         `json:"securityProtocol,omitempty"`
	SaslUsername     *string         `json:"saslUsername,omitempty"`
	SaslPassword     *string         `json:"saslPassword,omitempty"`
}

type ElasticSearchLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider LoggingProvider `json:"provider,omitempty"`
	Uri      string          `json:"uri"`
	Index    string          `json:"index"`
	Username *string         `json:"username,omitempty"`
	Password *string         `json:"password,omitempty"`
}

type SplunkLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider       LoggingProvider `json:"provider,omitempty"`
	HecEndpointUrl string          `json:"hecEndpointUrl"`
	Index          string          `json:"index"`
	HecToken       string          `json:"hecToken"`
}

type AzureOtelLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider         LoggingProvider `json:"provider,omitempty"`
	EndpointUrl      string          `json:"endpointUrl"`
	ResourceName     string          `json:"resourceName"`
	ConnectionString string          `json:"connectionString"`
}

type KibanaLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider LoggingProvider `json:"provider,omitempty"`
	Uri      string          `json:"uri"`
	SpaceId  *string         `json:"spaceId,omitempty"`
	ApiKey   string          `json:"apiKey"`
}

type LocalFileLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider LoggingProvider `json:"provider,omitempty"`
	RootPath *string         `json:"rootPath,omitempty"`
}

type MembershipProvider string

const (
	MembershipProviderAppleSignIn  MembershipProvider = "AppleSignIn"
	MembershipProviderGoogleSignIn                    = "GoogleSignIn"
	MembershipProviderGoogle                          = "Google"
	MembershipProviderFacebook                        = "Facebook"
	MembershipProviderX                               = "X"
	MembershipProviderGitHub                          = "GitHub"
	MembershipProviderLinkedIn                        = "LinkedIn"
	MembershipProviderOkta                            = "Okta"
	MembershipProviderMicrosoft                       = "Microsoft"
)

type MembershipIntegrationRequest struct {
	IntegrationId   *string            `json:"integrationId,omitempty"`
	Provider        MembershipProvider `json:"provider,omitempty"`
	IntegrationName string             `json:"integrationName"`
	IsEnabled       bool               `json:"isEnabled,omitempty"`
}

type OktaMembershipIntegrationRequest struct {
	MembershipIntegrationRequest
	Provider     MembershipProvider `json:"provider,omitempty"`
	Domain       string             `json:"domain"`
	ClientId     string             `json:"clientId"`
	ClientSecret string             `json:"clientSecret"`
}

type XMembershipIntegrationRequest struct {
	MembershipIntegrationRequest
	Provider     MembershipProvider `json:"provider,omitempty"`
	ApiKey       string             `json:"apiKey"`
	ApiSecretKey string             `json:"apiSecretKey"`
}

type GoogleMembershipIntegrationRequest struct {
	MembershipIntegrationRequest
	Provider        MembershipProvider `json:"provider,omitempty"`
	ClientId        string             `json:"clientId"`
	ClientSecret    string             `json:"clientSecret"`
	NativeClientIds []string           `json:"nativeClientIds,omitempty"`
}

type MicrosoftMembershipIntegrationRequest struct {
	MembershipIntegrationRequest
	Provider     MembershipProvider `json:"provider,omitempty"`
	TenantId     string             `json:"tenantId"`
	ClientId     string             `json:"clientId"`
	ClientSecret string             `json:"clientSecret"`
}

type GitHubMembershipIntegrationRequest struct {
	MembershipIntegrationRequest
	Provider     MembershipProvider `json:"provider,omitempty"`
	ClientId     string             `json:"clientId"`
	ClientSecret string             `json:"clientSecret"`
}

type MetaMembershipIntegrationRequest struct {
	MembershipIntegrationRequest
	Provider  MembershipProvider `json:"provider,omitempty"`
	AppId     string             `json:"appId"`
	AppSecret string             `json:"appSecret"`
}

type AppleMembershipIntegrationRequest struct {
	MembershipIntegrationRequest
	Provider     MembershipProvider `json:"provider,omitempty"`
	TeamId       string             `json:"teamId"`
	AppBundleId  string             `json:"appBundleId"`
	ServiceId    string             `json:"serviceId"`
	KeyId        string             `json:"keyId"`
	PrivateKey   string             `json:"privateKey"`
	IsProduction bool               `json:"isProduction,omitempty"`
}

type PaymentGatewayPlatform string

const (
	PaymentGatewayPlatformStripe       PaymentGatewayPlatform = "Stripe"
	PaymentGatewayPlatformAdyen                               = "Adyen"
	PaymentGatewayPlatformPaddle                              = "Paddle"
	PaymentGatewayPlatformLemonSqueezy                        = "LemonSqueezy"
	PaymentGatewayPlatformAppleInApp                          = "AppleInApp"
	PaymentGatewayPlatformGoogleInApp                         = "GoogleInApp"
	PaymentGatewayPlatformShopify                             = "Shopify"
	PaymentGatewayPlatformWooCommerce                         = "WooCommerce"
	PaymentGatewayPlatformMagento                             = "Magento"
	PaymentGatewayPlatformPayPal                              = "PayPal"
	PaymentGatewayPlatformBraintree                           = "Braintree"
	PaymentGatewayPlatformAuthorizeNet                        = "AuthorizeNet"
	PaymentGatewayPlatformCheckOutCom                         = "CheckOutCom"
	PaymentGatewayPlatformMollie                              = "Mollie"
	PaymentGatewayPlatformWorldpay                            = "Worldpay"
	PaymentGatewayPlatformMontonio                            = "Montonio"
	PaymentGatewayPlatformNeopay                              = "Neopay"
)

type PaymentIntegrationRequest struct {
	IntegrationId   *string                `json:"integrationId,omitempty"`
	Provider        PaymentGatewayPlatform `json:"provider,omitempty"`
	IntegrationName string                 `json:"integrationName"`
	IsEnabled       bool                   `json:"isEnabled,omitempty"`
}

type LemonSqueezyPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider             PaymentGatewayPlatform `json:"provider,omitempty"`
	StoreId              string                 `json:"storeId"`
	ApiKey               string                 `json:"apiKey"`
	WebhookSigningSecret string                 `json:"webhookSigningSecret"`
	IsTestMode           bool                   `json:"isTestMode,omitempty"`
}

type AdyenPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider        PaymentGatewayPlatform `json:"provider,omitempty"`
	MerchantAccount string                 `json:"merchantAccount"`
	ApiKey          string                 `json:"apiKey"`
	Environment     string                 `json:"environment"`
	WebhookId       *string                `json:"webhookId,omitempty"`
	WebhookHmacKey  *string                `json:"webhookHmacKey,omitempty"`
}

type MolliePaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider             PaymentGatewayPlatform `json:"provider,omitempty"`
	ProfileId            string                 `json:"profileId"`
	ApiKey               string                 `json:"apiKey"`
	IsTestMode           bool                   `json:"isTestMode,omitempty"`
	WebhookSigningSecret *string                `json:"webhookSigningSecret,omitempty"`
}

type PaddlePaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider                 PaymentGatewayPlatform `json:"provider,omitempty"`
	ApiKey                   string                 `json:"apiKey"`
	WebhookEndpointSecretKey string                 `json:"webhookEndpointSecretKey"`
	Environment              string                 `json:"environment"`
	ClientSideToken          *string                `json:"clientSideToken,omitempty"`
}

type PayPalPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider     PaymentGatewayPlatform `json:"provider,omitempty"`
	ClientId     string                 `json:"clientId"`
	ClientSecret string                 `json:"clientSecret"`
	Environment  string                 `json:"environment"`
	BrandName    *string                `json:"brandName,omitempty"`
	WebhookId    *string                `json:"webhookId,omitempty"`
}

type StripePaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider             PaymentGatewayPlatform `json:"provider,omitempty"`
	PublishableKey       string                 `json:"publishableKey"`
	SecretKey            string                 `json:"secretKey"`
	WebhookSigningSecret string                 `json:"webhookSigningSecret"`
	WebhookEndpointId    *string                `json:"webhookEndpointId,omitempty"`
	DefaultCurrency      *string                `json:"defaultCurrency,omitempty"`
}

type AppleInAppPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider                              PaymentGatewayPlatform `json:"provider,omitempty"`
	WebhookBundleId                       string                 `json:"webhookBundleId"`
	MerchantIdentifier                    *string                `json:"merchantIdentifier,omitempty"`
	MerchantDomain                        *string                `json:"merchantDomain,omitempty"`
	DisplayName                           *string                `json:"displayName,omitempty"`
	MerchantIdentityCertificateP12Base64  *string                `json:"merchantIdentityCertificateP12Base64,omitempty"`
	MerchantIdentityCertificatePassword   *string                `json:"merchantIdentityCertificatePassword,omitempty"`
	PaymentProcessingCertificateP12Base64 *string                `json:"paymentProcessingCertificateP12Base64,omitempty"`
	PaymentProcessingCertificatePassword  *string                `json:"paymentProcessingCertificatePassword,omitempty"`
}

type GoogleInAppPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider PaymentGatewayPlatform `json:"provider,omitempty"`
	/** @description Keyless (the default when omitted; no stored secret) or AccessKey (a stored service-account JSON key, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret) or AccessKey (a stored service-account JSON key, less secure).")
	AuthMode           *CloudAuthMode `json:"authMode,omitempty"`
	WebhookPackageName string         `json:"webhookPackageName"`
	MerchantId         *string        `json:"merchantId,omitempty"`
	MerchantName       *string        `json:"merchantName,omitempty"`
	Gateway            *string        `json:"gateway,omitempty"`
	/** @description Keyless: the Google Cloud project NUMBER (digits) that holds the workload identity pool. */
	// @ApiMember(Description="Keyless: the Google Cloud project NUMBER (digits) that holds the workload identity pool.")
	ProjectNumber *string `json:"projectNumber,omitempty"`
	/** @description Keyless: the workload identity pool id (4–32 lowercase letters, digits and hyphens). */
	// @ApiMember(Description="Keyless: the workload identity pool id (4–32 lowercase letters, digits and hyphens).")
	PoolId *string `json:"poolId,omitempty"`
	/** @description Keyless: the workload identity pool provider id (4–32 lowercase letters, digits and hyphens). */
	// @ApiMember(Description="Keyless: the workload identity pool provider id (4–32 lowercase letters, digits and hyphens).")
	ProviderId *string `json:"providerId,omitempty"`
	/** @description Keyless: the email of the service account Norbix acts as (…@<project>.iam.gserviceaccount.com). */
	// @ApiMember(Description="Keyless: the email of the service account Norbix acts as (…@<project>.iam.gserviceaccount.com).")
	ServiceAccountEmail *string `json:"serviceAccountEmail,omitempty"`
	/** @description AccessKey: the service-account JSON key. A Google Pay gateway token may also go here, in either mode. */
	// @ApiMember(Description="AccessKey: the service-account JSON key. A Google Pay gateway token may also go here, in either mode.")
	PrivateKeyOrToken *string `json:"privateKeyOrToken,omitempty"`
	GatewayMerchantId *string `json:"gatewayMerchantId,omitempty"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk *bool `json:"acceptKeyRisk,omitempty"`
	/** @description Re-save only: true removes the saved key or token. An empty privateKeyOrToken keeps the saved one (review batch 3, D3). */
	// @ApiMember(Description="Re-save only: true removes the saved key or token. An empty privateKeyOrToken keeps the saved one (review batch 3, D3).")
	RemovePrivateKeyOrToken *bool `json:"removePrivateKeyOrToken,omitempty"`
}

type MontonioPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider  PaymentGatewayPlatform `json:"provider,omitempty"`
	AccessKey string                 `json:"accessKey"`
	SecretKey string                 `json:"secretKey"`
	IsSandbox *bool                  `json:"isSandbox,omitempty"`
	Locale    *string                `json:"locale,omitempty"`
}

type NeopayPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider   PaymentGatewayPlatform `json:"provider,omitempty"`
	ProjectId  string                 `json:"projectId"`
	ProjectKey string                 `json:"projectKey"`
	IsSandbox  *bool                  `json:"isSandbox,omitempty"`
	Country    *string                `json:"country,omitempty"`
	Locale     *string                `json:"locale,omitempty"`
}

type ShopifyPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider      PaymentGatewayPlatform `json:"provider,omitempty"`
	ShopDomain    string                 `json:"shopDomain"`
	WebhookSecret string                 `json:"webhookSecret"`
}

type WooCommercePaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider       PaymentGatewayPlatform `json:"provider,omitempty"`
	StoreUrl       string                 `json:"storeUrl"`
	WebhookSecret  string                 `json:"webhookSecret"`
	ConsumerKey    *string                `json:"consumerKey,omitempty"`
	ConsumerSecret *string                `json:"consumerSecret,omitempty"`
}

type MagentoPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider      PaymentGatewayPlatform `json:"provider,omitempty"`
	StoreUrl      string                 `json:"storeUrl"`
	WebhookSecret string                 `json:"webhookSecret"`
}

type BraintreePaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider      PaymentGatewayPlatform `json:"provider,omitempty"`
	MerchantId    string                 `json:"merchantId"`
	Environment   string                 `json:"environment"`
	PrivateKey    string                 `json:"privateKey"`
	WebhookSecret *string                `json:"webhookSecret,omitempty"`
}

type AuthorizeNetPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider            PaymentGatewayPlatform `json:"provider,omitempty"`
	MerchantLoginId     string                 `json:"merchantLoginId"`
	Environment         string                 `json:"environment"`
	TransactionKey      string                 `json:"transactionKey"`
	WebhookSignatureKey *string                `json:"webhookSignatureKey,omitempty"`
}

type CheckOutComPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider        PaymentGatewayPlatform `json:"provider,omitempty"`
	MerchantAccount string                 `json:"merchantAccount"`
	Environment     string                 `json:"environment"`
	SecretKey       string                 `json:"secretKey"`
	WebhookSecret   *string                `json:"webhookSecret,omitempty"`
}

type WorldpayPaymentIntegrationRequest struct {
	PaymentIntegrationRequest
	Provider      PaymentGatewayPlatform `json:"provider,omitempty"`
	MerchantCode  string                 `json:"merchantCode"`
	Environment   string                 `json:"environment"`
	ApiKey        string                 `json:"apiKey"`
	WebhookSecret string                 `json:"webhookSecret"`
}

// @DataContract
type PushProvider string

const (
	PushProviderAppleApns            PushProvider = "AppleApns"
	PushProviderSafariWeb                         = "SafariWeb"
	PushProviderSafariPush                        = "SafariPush"
	PushProviderAndroidFirebase                   = "AndroidFirebase"
	PushProviderChromeWeb                         = "ChromeWeb"
	PushProviderFirefoxWeb                        = "FirefoxWeb"
	PushProviderEdgeWeb                           = "EdgeWeb"
	PushProviderChromePush                        = "ChromePush"
	PushProviderCodeMashIosApp                    = "CodeMashIosApp"
	PushProviderCodeMashAndroidApp                = "CodeMashAndroidApp"
	PushProviderCodeMashSafariPlugin              = "CodeMashSafariPlugin"
	PushProviderCodeMashSafariWeb                 = "CodeMashSafariWeb"
	PushProviderCodeMashChromePlugin              = "CodeMashChromePlugin"
	PushProviderCodeMashChromeWeb                 = "CodeMashChromeWeb"
	PushProviderExpo                              = "Expo"
	PushProviderFake                              = "Fake"
)

type PushIntegrationRequest struct {
	IntegrationId   *string      `json:"integrationId,omitempty"`
	Provider        PushProvider `json:"provider,omitempty"`
	IntegrationName string       `json:"integrationName"`
	IsEnabled       bool         `json:"isEnabled,omitempty"`
}

type EdgeWebPushIntegrationRequest struct {
	PushIntegrationRequest
	Provider PushProvider `json:"provider,omitempty"`
	/** @description VAPID public key (URL-safe Base-64, 65 bytes), generated together with the private key — e.g. `npx web-push generate-vapid-keys`. The browser subscribes with it as applicationServerKey. */
	// @ApiMember(Description="VAPID public key (URL-safe Base-64, 65 bytes), generated together with the private key — e.g. `npx web-push generate-vapid-keys`. The browser subscribes with it as applicationServerKey.", IsRequired=true)
	VapidPublicKey string `json:"vapidPublicKey"`
	/** @description VAPID private key (URL-safe Base-64, 32 bytes). Stored as a secret. */
	// @ApiMember(Description="VAPID private key (URL-safe Base-64, 32 bytes). Stored as a secret.", IsRequired=true)
	VapidPrivateKey string `json:"vapidPrivateKey"`
	/** @description Contact e-mail the browser push services can reach you at, e.g. admin@example.com. An e-mail address only (no URL); it is sent as mailto:. */
	// @ApiMember(Description="Contact e-mail the browser push services can reach you at, e.g. admin@example.com. An e-mail address only (no URL); it is sent as mailto:.")
	Subject *string `json:"subject,omitempty"`
}

type ChromePluginPushIntegrationRequest struct {
	PushIntegrationRequest
	Provider PushProvider `json:"provider,omitempty"`
	/** @description The extension's Chrome id: 32 lower-case letters a–p, as shown on chrome://extensions. */
	// @ApiMember(Description="The extension's Chrome id: 32 lower-case letters a–p, as shown on chrome://extensions.", IsRequired=true)
	ExtensionId string `json:"extensionId"`
	/** @description VAPID public key (URL-safe Base-64, 65 bytes), generated together with the private key — e.g. `npx web-push generate-vapid-keys`. The browser subscribes with it as applicationServerKey. */
	// @ApiMember(Description="VAPID public key (URL-safe Base-64, 65 bytes), generated together with the private key — e.g. `npx web-push generate-vapid-keys`. The browser subscribes with it as applicationServerKey.", IsRequired=true)
	VapidPublicKey string `json:"vapidPublicKey"`
	/** @description VAPID private key (URL-safe Base-64, 32 bytes). Stored as a secret. */
	// @ApiMember(Description="VAPID private key (URL-safe Base-64, 32 bytes). Stored as a secret.", IsRequired=true)
	VapidPrivateKey string `json:"vapidPrivateKey"`
	/** @description Contact e-mail the browser push services can reach you at, e.g. admin@example.com. An e-mail address only (no URL); it is sent as mailto:. */
	// @ApiMember(Description="Contact e-mail the browser push services can reach you at, e.g. admin@example.com. An e-mail address only (no URL); it is sent as mailto:.")
	Subject *string `json:"subject,omitempty"`
}

type SafariPushIntegrationRequest struct {
	PushIntegrationRequest
	Provider             PushProvider `json:"provider,omitempty"`
	WebsitePushId        string       `json:"websitePushId"`
	CertificateP12Base64 string       `json:"certificateP12Base64"`
	CertificatePassword  string       `json:"certificatePassword"`
}

type ChromeWebPushIntegrationRequest struct {
	PushIntegrationRequest
	Provider PushProvider `json:"provider,omitempty"`
	/** @description VAPID public key (URL-safe Base-64, 65 bytes), generated together with the private key — e.g. `npx web-push generate-vapid-keys`. The browser subscribes with it as applicationServerKey. */
	// @ApiMember(Description="VAPID public key (URL-safe Base-64, 65 bytes), generated together with the private key — e.g. `npx web-push generate-vapid-keys`. The browser subscribes with it as applicationServerKey.", IsRequired=true)
	VapidPublicKey string `json:"vapidPublicKey"`
	/** @description VAPID private key (URL-safe Base-64, 32 bytes). Stored as a secret. */
	// @ApiMember(Description="VAPID private key (URL-safe Base-64, 32 bytes). Stored as a secret.", IsRequired=true)
	VapidPrivateKey string `json:"vapidPrivateKey"`
	/** @description Contact e-mail the browser push services can reach you at, e.g. admin@example.com. An e-mail address only (no URL); it is sent as mailto:. */
	// @ApiMember(Description="Contact e-mail the browser push services can reach you at, e.g. admin@example.com. An e-mail address only (no URL); it is sent as mailto:.")
	Subject *string `json:"subject,omitempty"`
}

type FirefoxWebPushIntegrationRequest struct {
	PushIntegrationRequest
	Provider PushProvider `json:"provider,omitempty"`
	/** @description VAPID public key (URL-safe Base-64, 65 bytes), generated together with the private key — e.g. `npx web-push generate-vapid-keys`. The browser subscribes with it as applicationServerKey. */
	// @ApiMember(Description="VAPID public key (URL-safe Base-64, 65 bytes), generated together with the private key — e.g. `npx web-push generate-vapid-keys`. The browser subscribes with it as applicationServerKey.", IsRequired=true)
	VapidPublicKey string `json:"vapidPublicKey"`
	/** @description VAPID private key (URL-safe Base-64, 32 bytes). Stored as a secret. */
	// @ApiMember(Description="VAPID private key (URL-safe Base-64, 32 bytes). Stored as a secret.", IsRequired=true)
	VapidPrivateKey string `json:"vapidPrivateKey"`
	/** @description Contact e-mail the browser push services can reach you at, e.g. admin@example.com. An e-mail address only (no URL); it is sent as mailto:. */
	// @ApiMember(Description="Contact e-mail the browser push services can reach you at, e.g. admin@example.com. An e-mail address only (no URL); it is sent as mailto:.")
	Subject *string `json:"subject,omitempty"`
}

type AndroidFirebasePushIntegrationRequest struct {
	PushIntegrationRequest
	Provider PushProvider `json:"provider,omitempty"`
	/** @description Keyless (the default when omitted; no stored secret) or AccessKey (a stored service-account JSON key, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret) or AccessKey (a stored service-account JSON key, less secure).")
	AuthMode *CloudAuthMode `json:"authMode,omitempty"`
	/** @description The Firebase project id. */
	// @ApiMember(Description="The Firebase project id.")
	ProjectId string `json:"projectId"`
	/** @description AccessKey: the client_email of the service-account key. Keyless: leave empty. */
	// @ApiMember(Description="AccessKey: the client_email of the service-account key. Keyless: leave empty.")
	ClientEmail string `json:"clientEmail"`
	/** @description Keyless: the Google Cloud project NUMBER (digits) that holds the workload identity pool. */
	// @ApiMember(Description="Keyless: the Google Cloud project NUMBER (digits) that holds the workload identity pool.")
	ProjectNumber *string `json:"projectNumber,omitempty"`
	/** @description Keyless: the workload identity pool id (4–32 lowercase letters, digits and hyphens). */
	// @ApiMember(Description="Keyless: the workload identity pool id (4–32 lowercase letters, digits and hyphens).")
	PoolId *string `json:"poolId,omitempty"`
	/** @description Keyless: the workload identity pool provider id (4–32 lowercase letters, digits and hyphens). */
	// @ApiMember(Description="Keyless: the workload identity pool provider id (4–32 lowercase letters, digits and hyphens).")
	ProviderId *string `json:"providerId,omitempty"`
	/** @description Keyless: the email of the service account Norbix acts as (…@<project>.iam.gserviceaccount.com). */
	// @ApiMember(Description="Keyless: the email of the service account Norbix acts as (…@<project>.iam.gserviceaccount.com).")
	ServiceAccountEmail *string `json:"serviceAccountEmail,omitempty"`
	/** @description AccessKey: the service-account JSON key. */
	// @ApiMember(Description="AccessKey: the service-account JSON key.")
	ServiceAccountJson *string `json:"serviceAccountJson,omitempty"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk *bool `json:"acceptKeyRisk,omitempty"`
}

type AppleApnsPushIntegrationRequest struct {
	PushIntegrationRequest
	Provider     PushProvider `json:"provider,omitempty"`
	TeamId       string       `json:"teamId"`
	AppBundleId  string       `json:"appBundleId"`
	KeyId        string       `json:"keyId"`
	PrivateKey   string       `json:"privateKey"`
	IsProduction bool         `json:"isProduction,omitempty"`
}

type FakePushIntegrationRequest struct {
	PushIntegrationRequest
	Provider PushProvider `json:"provider,omitempty"`
}

type SmsProvider string

const (
	SmsProviderTwilio   SmsProvider = "Twilio"
	SmsProviderVonage               = "Vonage"
	SmsProviderPlivo                = "Plivo"
	SmsProviderTelnyx               = "Telnyx"
	SmsProviderBird                 = "Bird"
	SmsProviderTelesign             = "Telesign"
	SmsProviderSinch                = "Sinch"
	SmsProviderFake                 = "Fake"
)

type SmsIntegrationRequest struct {
	IntegrationId   *string     `json:"integrationId,omitempty"`
	Provider        SmsProvider `json:"provider,omitempty"`
	IntegrationName string      `json:"integrationName"`
	IsEnabled       bool        `json:"isEnabled,omitempty"`
}

type BirdSmsIntegrationRequest struct {
	SmsIntegrationRequest
	Provider   SmsProvider `json:"provider,omitempty"`
	Originator string      `json:"originator"`
	Region     string      `json:"region"`
	ApiKey     string      `json:"apiKey"`
}

type PlivoSmsIntegrationRequest struct {
	SmsIntegrationRequest
	Provider        SmsProvider `json:"provider,omitempty"`
	AuthId          string      `json:"authId"`
	FromPhoneNumber string      `json:"fromPhoneNumber"`
	AuthToken       string      `json:"authToken"`
}

type SinchSmsIntegrationRequest struct {
	SmsIntegrationRequest
	Provider        SmsProvider `json:"provider,omitempty"`
	ServicePlanId   string      `json:"servicePlanId"`
	FromPhoneNumber string      `json:"fromPhoneNumber"`
	ApiKey          string      `json:"apiKey"`
	ApiSecret       string      `json:"apiSecret"`
}

type TelesignSmsIntegrationRequest struct {
	SmsIntegrationRequest
	Provider   SmsProvider `json:"provider,omitempty"`
	CustomerId string      `json:"customerId"`
	FromSender string      `json:"fromSender"`
	ApiKey     string      `json:"apiKey"`
}

type TelnyxSmsIntegrationRequest struct {
	SmsIntegrationRequest
	Provider           SmsProvider `json:"provider,omitempty"`
	MessagingProfileId string      `json:"messagingProfileId"`
	FromPhoneNumber    string      `json:"fromPhoneNumber"`
	ApiKey             string      `json:"apiKey"`
}

type TwilioSmsIntegrationRequest struct {
	SmsIntegrationRequest
	Provider              SmsProvider `json:"provider,omitempty"`
	AccountSid            string      `json:"accountSid"`
	FromPhoneNumber       string      `json:"fromPhoneNumber"`
	AuthToken             string      `json:"authToken"`
	DeliveryEventsEnabled *bool       `json:"deliveryEventsEnabled,omitempty"`
	StatusCallbackUrl     *string     `json:"statusCallbackUrl,omitempty"`
}

type VonageSmsIntegrationRequest struct {
	SmsIntegrationRequest
	Provider   SmsProvider `json:"provider,omitempty"`
	ApiKey     string      `json:"apiKey"`
	FromSender string      `json:"fromSender"`
	ApiSecret  string      `json:"apiSecret"`
}

type FakeSmsIntegrationRequest struct {
	SmsIntegrationRequest
	Provider SmsProvider `json:"provider,omitempty"`
}

type CodeProvider string

const (
	CodeProviderAwsLambda            CodeProvider = "AwsLambda"
	CodeProviderAzureFunctions                    = "AzureFunctions"
	CodeProviderGoogleCloudFunctions              = "GoogleCloudFunctions"
	CodeProviderPipedream                         = "Pipedream"
	CodeProviderZapier                            = "Zapier"
	CodeProviderCloudflareWorkers                 = "CloudflareWorkers"
	CodeProviderVercel                            = "Vercel"
	CodeProviderNetlify                           = "Netlify"
	CodeProviderSupabaseEdge                      = "SupabaseEdge"
	CodeProviderModal                             = "Modal"
	CodeProviderFake                              = "Fake"
)

type CodeIntegrationRequest struct {
	IntegrationId   *string      `json:"integrationId,omitempty"`
	Provider        CodeProvider `json:"provider,omitempty"`
	IntegrationName string       `json:"integrationName"`
	IsEnabled       bool         `json:"isEnabled,omitempty"`
}

type AwsLambdaCodeIntegrationRequest struct {
	CodeIntegrationRequest
	Provider CodeProvider `json:"provider,omitempty"`
	/** @description Keyless (the default when omitted; no stored secret), CrossAccountRole (no stored secret; the install must run on AWS) or AccessKey (a stored IAM access key, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret), CrossAccountRole (no stored secret; the install must run on AWS) or AccessKey (a stored IAM access key, less secure).")
	AuthMode *CloudAuthMode `json:"authMode,omitempty"`
	Region   string         `json:"region"`
	/** @description Keyless: the ARN of the role that trusts this integration's Norbix token. CrossAccountRole: the ARN of the role that trusts this install's AWS account. */
	// @ApiMember(Description="Keyless: the ARN of the role that trusts this integration's Norbix token. CrossAccountRole: the ARN of the role that trusts this install's AWS account.")
	RoleArn *string `json:"roleArn,omitempty"`
	/** @description CrossAccountRole: this Norbix account's id (the role's trust names it as sts:ExternalId). Any other value is refused. */
	// @ApiMember(Description="CrossAccountRole: this Norbix account's id (the role's trust names it as sts:ExternalId). Any other value is refused.")
	ExternalId *string `json:"externalId,omitempty"`
	/** @description AccessKey: the IAM access key id. */
	// @ApiMember(Description="AccessKey: the IAM access key id.")
	AccessKey *string `json:"accessKey,omitempty"`
	/** @description AccessKey: the IAM secret access key. */
	// @ApiMember(Description="AccessKey: the IAM secret access key.")
	SecretKey *string `json:"secretKey,omitempty"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk *bool `json:"acceptKeyRisk,omitempty"`
}

type AzureFunctionsCodeIntegrationRequest struct {
	CodeIntegrationRequest
	Provider              CodeProvider   `json:"provider,omitempty"`
	AuthMode              *CloudAuthMode `json:"authMode,omitempty"`
	FunctionAppName       string         `json:"functionAppName"`
	ResourceGroup         *string        `json:"resourceGroup,omitempty"`
	SubscriptionId        *string        `json:"subscriptionId,omitempty"`
	TenantId              *string        `json:"tenantId,omitempty"`
	ClientId              *string        `json:"clientId,omitempty"`
	ConnectionStringOrKey string         `json:"connectionStringOrKey"`
	AcceptKeyRisk         *bool          `json:"acceptKeyRisk,omitempty"`
}

type GoogleCloudFunctionsCodeIntegrationRequest struct {
	CodeIntegrationRequest
	Provider CodeProvider `json:"provider,omitempty"`
	/** @description Keyless (the default when omitted; no stored secret) or AccessKey (a stored service-account JSON key, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret) or AccessKey (a stored service-account JSON key, less secure).")
	AuthMode *CloudAuthMode `json:"authMode,omitempty"`
	/** @description The Google Cloud project id the functions live in. */
	// @ApiMember(Description="The Google Cloud project id the functions live in.")
	ProjectId string  `json:"projectId"`
	Region    *string `json:"region,omitempty"`
	/** @description Keyless: the Google Cloud project NUMBER (digits) that holds the workload identity pool. */
	// @ApiMember(Description="Keyless: the Google Cloud project NUMBER (digits) that holds the workload identity pool.")
	ProjectNumber *string `json:"projectNumber,omitempty"`
	/** @description Keyless: the workload identity pool id (4–32 lowercase letters, digits and hyphens). */
	// @ApiMember(Description="Keyless: the workload identity pool id (4–32 lowercase letters, digits and hyphens).")
	PoolId *string `json:"poolId,omitempty"`
	/** @description Keyless: the workload identity pool provider id (4–32 lowercase letters, digits and hyphens). */
	// @ApiMember(Description="Keyless: the workload identity pool provider id (4–32 lowercase letters, digits and hyphens).")
	ProviderId *string `json:"providerId,omitempty"`
	/** @description Keyless: the email of the service account Norbix acts as (…@<project>.iam.gserviceaccount.com). */
	// @ApiMember(Description="Keyless: the email of the service account Norbix acts as (…@<project>.iam.gserviceaccount.com).")
	ServiceAccountEmail *string `json:"serviceAccountEmail,omitempty"`
	/** @description AccessKey: the service-account JSON key. */
	// @ApiMember(Description="AccessKey: the service-account JSON key.")
	ServiceAccountJsonKey *string `json:"serviceAccountJsonKey,omitempty"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk *bool `json:"acceptKeyRisk,omitempty"`
}

type LlmProvider string

const (
	LlmProviderOpenAI       LlmProvider = "OpenAI"
	LlmProviderAnthropic                = "Anthropic"
	LlmProviderOllama                   = "Ollama"
	LlmProviderGroq                     = "Groq"
	LlmProviderGoogle                   = "Google"
	LlmProviderMistral                  = "Mistral"
	LlmProviderOpenRouter               = "OpenRouter"
	LlmProviderGrok                     = "Grok"
	LlmProviderNorbixHosted             = "NorbixHosted"
)

type LlmModelOptionRequest struct {
	Id          string  `json:"id"`
	DisplayName *string `json:"displayName,omitempty"`
}

type LlmIntegrationRequest struct {
	IntegrationId   *string                 `json:"integrationId,omitempty"`
	Provider        LlmProvider             `json:"provider,omitempty"`
	IntegrationName string                  `json:"integrationName"`
	IsEnabled       bool                    `json:"isEnabled,omitempty"`
	Endpoint        *string                 `json:"endpoint,omitempty"`
	DefaultModel    *string                 `json:"defaultModel,omitempty"`
	IsDefault       bool                    `json:"isDefault,omitempty"`
	Models          []LlmModelOptionRequest `json:"models,omitempty"`
}

type OllamaLlmIntegrationRequest struct {
	LlmIntegrationRequest
	Provider LlmProvider `json:"provider,omitempty"`
}

type OpenRouterLlmIntegrationRequest struct {
	LlmIntegrationRequest
	Provider LlmProvider `json:"provider,omitempty"`
	ApiKey   string      `json:"apiKey"`
}

type MistralLlmIntegrationRequest struct {
	LlmIntegrationRequest
	Provider LlmProvider `json:"provider,omitempty"`
	ApiKey   string      `json:"apiKey"`
}

type GrokLlmIntegrationRequest struct {
	LlmIntegrationRequest
	Provider LlmProvider `json:"provider,omitempty"`
	ApiKey   string      `json:"apiKey"`
}

type GroqLlmIntegrationRequest struct {
	LlmIntegrationRequest
	Provider LlmProvider `json:"provider,omitempty"`
	ApiKey   string      `json:"apiKey"`
}

type GoogleLlmIntegrationRequest struct {
	LlmIntegrationRequest
	Provider LlmProvider `json:"provider,omitempty"`
	ApiKey   string      `json:"apiKey"`
}

type AnthropicLlmIntegrationRequest struct {
	LlmIntegrationRequest
	Provider LlmProvider `json:"provider,omitempty"`
	ApiKey   string      `json:"apiKey"`
}

type OpenAiLlmIntegrationRequest struct {
	LlmIntegrationRequest
	Provider LlmProvider `json:"provider,omitempty"`
	ApiKey   string      `json:"apiKey"`
}

type McpProvider string

const (
	McpProviderDocker         McpProvider = "Docker"
	McpProviderObsidian                   = "Obsidian"
	McpProviderGoogleCalendar             = "GoogleCalendar"
	McpProviderStripe                     = "Stripe"
	McpProviderGitHub                     = "GitHub"
	McpProviderMongoDb                    = "MongoDb"
	McpProviderPlaywright                 = "Playwright"
	McpProviderBraveSearch                = "BraveSearch"
)

type McpTransport string

const (
	McpTransportSse        McpTransport = "Sse"
	McpTransportHttpStream              = "HttpStream"
	McpTransportStdio                   = "Stdio"
)

type McpIntegrationRequest struct {
	IntegrationId   *string      `json:"integrationId,omitempty"`
	Provider        McpProvider  `json:"provider,omitempty"`
	Transport       McpTransport `json:"transport,omitempty"`
	IntegrationName string       `json:"integrationName"`
	IsEnabled       bool         `json:"isEnabled,omitempty"`
	Name            string       `json:"name"`
	Category        string       `json:"category"`
	Description     string       `json:"description"`
	Icon            string       `json:"icon"`
}

type PlaywrightMcpIntegrationRequest struct {
	McpIntegrationRequest
	Provider  McpProvider  `json:"provider,omitempty"`
	Transport McpTransport `json:"transport,omitempty"`
	Command   *string      `json:"command,omitempty"`
	Args      []string     `json:"args,omitempty"`
	Headless  string       `json:"headless"`
}

type MongoDbMcpIntegrationRequest struct {
	McpIntegrationRequest
	Provider         McpProvider  `json:"provider,omitempty"`
	Transport        McpTransport `json:"transport,omitempty"`
	Command          *string      `json:"command,omitempty"`
	Args             []string     `json:"args,omitempty"`
	ConnectionString string       `json:"connectionString"`
}

type GitHubMcpIntegrationRequest struct {
	McpIntegrationRequest
	Provider    McpProvider  `json:"provider,omitempty"`
	Transport   McpTransport `json:"transport,omitempty"`
	ServerUrl   string       `json:"serverUrl"`
	AccessToken string       `json:"accessToken"`
}

type StripeMcpIntegrationRequest struct {
	McpIntegrationRequest
	Provider  McpProvider  `json:"provider,omitempty"`
	Transport McpTransport `json:"transport,omitempty"`
	ServerUrl string       `json:"serverUrl"`
	ApiKey    string       `json:"apiKey"`
}

type BraveSearchMcpIntegrationRequest struct {
	McpIntegrationRequest
	Provider  McpProvider  `json:"provider,omitempty"`
	Transport McpTransport `json:"transport,omitempty"`
	ServerUrl string       `json:"serverUrl"`
	ApiKey    string       `json:"apiKey"`
}

type ObsidianMcpIntegrationRequest struct {
	McpIntegrationRequest
	Provider             McpProvider       `json:"provider,omitempty"`
	Transport            McpTransport      `json:"transport,omitempty"`
	Command              *string           `json:"command,omitempty"`
	Args                 []string          `json:"args,omitempty"`
	EnvironmentVariables map[string]string `json:"environmentVariables,omitempty"`
}

type CommunicationChannel string

const (
	CommunicationChannelTransactional CommunicationChannel = "Transactional"
	CommunicationChannelMarketing                          = "Marketing"
	CommunicationChannelSystem                             = "System"
)

type NotificationMedium string

const (
	NotificationMediumEmail NotificationMedium = "Email"
	NotificationMediumSms                      = "Sms"
	NotificationMediumPush                     = "Push"
)

// @DataContract
type TemplateDto struct {
	// @DataMember
	Id *string `json:"id,omitempty"`
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	TemplateName string `json:"templateName"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	CommunicationChannel CommunicationChannel `json:"communicationChannel,omitempty"`
	// @DataMember
	Medium NotificationMedium `json:"medium,omitempty"`
	// @DataMember
	IsActive bool `json:"isActive,omitempty"`
	// @DataMember
	Tags []string `json:"tags,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
}

type EmailTemplateEngine string

const (
	EmailTemplateEngineNotSet     EmailTemplateEngine = "NotSet"
	EmailTemplateEngineHandlebars                     = "Handlebars"
	EmailTemplateEngineMjml                           = "Mjml"
	EmailTemplateEngineLiquid                         = "Liquid"
	EmailTemplateEngineRazor                          = "Razor"
	EmailTemplateEngineMustache                       = "Mustache"
)

// @DataContract
type EmailBodyDto struct {
	// @DataMember
	Structure *string `json:"structure,omitempty"`
	// @DataMember
	Code string `json:"code"`
	// @DataMember
	TemplateEngine EmailTemplateEngine `json:"templateEngine,omitempty"`
}

// @DataContract
type FileChecksumDto struct {
	// @DataMember(Order=1)
	Algorithm string `json:"algorithm"`
	// @DataMember(Order=2)
	Hash string `json:"hash"`
}

// @DataContract
type FileResourceDto struct {
	// @DataMember(Order=1)
	Id *string `json:"id,omitempty"`
	// @DataMember(Order=2)
	OriginalFileName string `json:"originalFileName"`
	// @DataMember(Order=3)
	Extension string `json:"extension"`
	// @DataMember(Order=4)
	StoredFileName string `json:"storedFileName"`
	// @DataMember(Order=5)
	SizeBytes *int64 `json:"sizeBytes,omitempty"`
	// @DataMember(Order=6)
	Checksum *FileChecksumDto `json:"checksum,omitempty"`
}

// @DataContract
type FileCopyDto struct {
	File    FileResourceRefDto `json:"file"`
	Variant string             `json:"variant"`
}

type FileResourceRefDto struct {
	// @DataMember(Order=1)
	Resource FileResourceDto `json:"resource"`
	// @DataMember(Order=2)
	IntegrationId string `json:"integrationId"`
	// @DataMember(Order=3)
	Provider FileProvider `json:"provider,omitempty"`
	// @DataMember(Order=4)
	Path string `json:"path"`
	// @DataMember(Order=5)
	PublicUrl *string `json:"publicUrl,omitempty"`
	// @DataMember(Order=6)
	IsPublic bool `json:"isPublic,omitempty"`
}

// @DataContract
type EmailMessageContentDto struct {
	// @DataMember
	Subject string `json:"subject"`
	// @DataMember
	Body EmailBodyDto `json:"body"`
	// @DataMember
	StaticAttachments []FileResourceRefDto `json:"staticAttachments,omitempty"`
}

// @DataContract
type EmailMessageTranslationDto struct {
	// @DataMember
	Language string `json:"language"`
	// @DataMember
	Content EmailMessageContentDto `json:"content"`
	// @DataMember
	StaticAttachments []FileResourceRefDto `json:"staticAttachments,omitempty"`
}

// @DataContract
type EmailTemplateDto struct {
	TemplateDto
	// @DataMember
	Translations []EmailMessageTranslationDto `json:"translations"`
	// @DataMember
	StaticAttachments []FileResourceRefDto `json:"staticAttachments,omitempty"`
}

// @DataContract
type PushMessageContentDto struct {
	// @DataMember
	Title string `json:"title"`
	// @DataMember
	Body string `json:"body"`
}

// @DataContract
type PushMessageTranslationDto struct {
	// @DataMember
	Language string `json:"language"`
	// @DataMember
	Content PushMessageContentDto `json:"content"`
}

// @DataContract
type PushTemplateDto struct {
	TemplateDto
	// @DataMember
	Translations []PushMessageTranslationDto `json:"translations"`
}

// @DataContract
type SmsMessageContentDto struct {
	// @DataMember
	Body string `json:"body"`
}

// @DataContract
type SmsMessageTranslationDto struct {
	// @DataMember
	Language string `json:"language"`
	// @DataMember
	Content SmsMessageContentDto `json:"content"`
}

// @DataContract
type SmsTemplateDto struct {
	TemplateDto
	// @DataMember
	Translations []SmsMessageTranslationDto `json:"translations"`
}

type SystemEmailTemplateTheme string

const (
	SystemEmailTemplateThemeText     SystemEmailTemplateTheme = "Text"
	SystemEmailTemplateThemeBranded                           = "Branded"
	SystemEmailTemplateThemeCreative                          = "Creative"
)

// @DataContract
type SystemEmailTemplateDto struct {
	EmailTemplateDto
	// @DataMember
	ImagePreview string `json:"imagePreview"`
	// @DataMember
	Theme SystemEmailTemplateTheme `json:"theme,omitempty"`
	// @DataMember
	SystemGroup string `json:"systemGroup"`
	// @DataMember
	SystemTags []string `json:"systemTags,omitempty"`
	// @DataMember
	ForTrigger *TriggerType `json:"forTrigger,omitempty"`
	// @DataMember
	HiddenSystemEmailTemplate bool `json:"hiddenSystemEmailTemplate,omitempty"`
}

// @Flags()
type RespectTimeZoneSettings int

const (
	RespectTimeZoneSettingsRespectToLastLoginZone           RespectTimeZoneSettings = 1
	RespectTimeZoneSettingsRespectToRegistrationZone        RespectTimeZoneSettings = 2
	RespectTimeZoneSettingsRespectToRegistrationProjectZone RespectTimeZoneSettings = 4
)

type EmailCampaignDeliverySettingsDto struct {
	// @DataMember
	RecipientsSourceType EmailCampaignRecipientsSourceTypes `json:"recipientsSourceType,omitempty"`
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens,omitempty"`
	// @DataMember
	CampaignTime *int64 `json:"campaignTime,omitempty"`
	// @DataMember
	RespectTimeZoneSettings *RespectTimeZoneSettings `json:"respectTimeZoneSettings,omitempty"`
}

// @DataContract
type TriggerActionEmailDto struct {
	TriggerActionDto
	// @DataMember
	TemplateId string `json:"templateId"`
	// @DataMember
	DeliverySettings EmailCampaignDeliverySettingsDto `json:"deliverySettings"`
	// @DataMember
	Language *string `json:"language,omitempty"`
	// @DataMember
	InitiatorId *string `json:"initiatorId,omitempty"`
}

type PushCampaignRecipientsSourceTypes string

const (
	PushCampaignRecipientsSourceTypesAllUsers       PushCampaignRecipientsSourceTypes = "AllUsers"
	PushCampaignRecipientsSourceTypesSpecifiedUsers                                   = "SpecifiedUsers"
	PushCampaignRecipientsSourceTypesCollection                                       = "Collection"
	PushCampaignRecipientsSourceTypesDevices                                          = "Devices"
	PushCampaignRecipientsSourceTypesAccountUsers                                     = "AccountUsers"
	PushCampaignRecipientsSourceTypesTriggerSubject                                   = "TriggerSubject"
)

// @DataContract
type PushCampaignDeliverySettingsDto struct {
	// @DataMember
	RecipientsSourceType PushCampaignRecipientsSourceTypes `json:"recipientsSourceType,omitempty"`
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens,omitempty"`
	// @DataMember
	CampaignTime *int64 `json:"campaignTime,omitempty"`
	// @DataMember
	RespectTimeZoneSettings *RespectTimeZoneSettings `json:"respectTimeZoneSettings,omitempty"`
}

// @DataContract
type TriggerActionPushDto struct {
	TriggerActionDto
	// @DataMember
	TemplateId string `json:"templateId"`
	// @DataMember
	DeliverySettings PushCampaignDeliverySettingsDto `json:"deliverySettings"`
	// @DataMember
	Language *string `json:"language,omitempty"`
	// @DataMember
	InitiatorId *string `json:"initiatorId,omitempty"`
}

// @DataContract
type FunctionRefDto struct {
	// @DataMember
	IntegrationId string `json:"integrationId"`
	// @DataMember
	Provider *CodeProvider `json:"provider,omitempty"`
	// @DataMember
	FunctionId string `json:"functionId"`
	// @DataMember
	Qualifier *string `json:"qualifier,omitempty"`
	// @DataMember
	DisplayName *string `json:"displayName,omitempty"`
}

type CodeInvocationType string

const (
	CodeInvocationTypeSync  CodeInvocationType = "Sync"
	CodeInvocationTypeAsync                    = "Async"
)

// @DataContract
type CodeDeliverySettingsDto struct {
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens,omitempty"`
}

// @DataContract
type TriggerActionCodeDto struct {
	TriggerActionDto
	// @DataMember
	FunctionRef *FunctionRefDto `json:"functionRef,omitempty"`
	// @DataMember
	RunAsUserId *string `json:"runAsUserId,omitempty"`
	// @DataMember
	InvocationType CodeInvocationType `json:"invocationType,omitempty"`
	// @DataMember
	Config *string `json:"config,omitempty"`
	// @DataMember
	DeliverySettings *CodeDeliverySettingsDto `json:"deliverySettings,omitempty"`
	// @DataMember
	FunctionId *string `json:"functionId,omitempty"`
	// @DataMember
	ActivationCode *string `json:"activationCode,omitempty"`
	// @DataMember
	Meta map[string]string `json:"meta,omitempty"`
}

// @DataContract
type WebhookDeliverySettingsDto struct {
	// @DataMember
	DestinationIds []string `json:"destinationIds,omitempty"`
	// @DataMember
	EventName *string `json:"eventName,omitempty"`
	// @DataMember
	ContentType *string `json:"contentType,omitempty"`
	// @DataMember
	IncludeRawPayload *bool `json:"includeRawPayload,omitempty"`
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens,omitempty"`
}

// @DataContract
type TriggerActionWebhookDto struct {
	TriggerActionDto
	// @DataMember
	DeliverySettings *WebhookDeliverySettingsDto `json:"deliverySettings,omitempty"`
}

type SmsCampaignRecipientsSourceTypes string

const (
	SmsCampaignRecipientsSourceTypesAllUsers       SmsCampaignRecipientsSourceTypes = "AllUsers"
	SmsCampaignRecipientsSourceTypesSpecifiedUsers                                  = "SpecifiedUsers"
	SmsCampaignRecipientsSourceTypesAccountUsers                                    = "AccountUsers"
	SmsCampaignRecipientsSourceTypesPhoneNumbers                                    = "PhoneNumbers"
	SmsCampaignRecipientsSourceTypesCollection                                      = "Collection"
	SmsCampaignRecipientsSourceTypesTriggerSubject                                  = "TriggerSubject"
)

// @DataContract
type SmsCampaignDeliverySettingsDto struct {
	// @DataMember
	RecipientsSourceType SmsCampaignRecipientsSourceTypes `json:"recipientsSourceType,omitempty"`
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens,omitempty"`
	// @DataMember
	CampaignTime *int64 `json:"campaignTime,omitempty"`
	// @DataMember
	RespectTimeZoneSettings *RespectTimeZoneSettings `json:"respectTimeZoneSettings,omitempty"`
}

// @DataContract
type TriggerActionSmsDto struct {
	TriggerActionDto
	// @DataMember
	TemplateId string `json:"templateId"`
	// @DataMember
	DeliverySettings SmsCampaignDeliverySettingsDto `json:"deliverySettings"`
	// @DataMember
	Language *string `json:"language,omitempty"`
	// @DataMember
	InitiatorId *string `json:"initiatorId,omitempty"`
}

// @DataContract
type SseDeliverySettingsDto struct {
	// @DataMember
	Audience string `json:"audience"`
	// @DataMember
	UserAuthIds []string `json:"userAuthIds,omitempty"`
	// @DataMember
	EventName *string `json:"eventName,omitempty"`
	// @DataMember
	PayloadType *string `json:"payloadType,omitempty"`
	// @DataMember
	PayloadTemplate *string `json:"payloadTemplate,omitempty"`
	// @DataMember
	Persist bool `json:"persist,omitempty"`
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens,omitempty"`
}

// @DataContract
type TriggerActionSseDto struct {
	TriggerActionDto
	// @DataMember
	DeliverySettings SseDeliverySettingsDto `json:"deliverySettings"`
}

// @DataContract
type TriggerActionMarketplaceDto struct {
	TriggerActionDto
	// @DataMember
	FunctionId string `json:"functionId"`
	// @DataMember
	Payload map[string]string `json:"payload,omitempty"`
	// @DataMember
	RunAsUserId *string `json:"runAsUserId,omitempty"`
}

// @DataContract
type TriggerActionWorkflowDto struct {
	TriggerActionDto
	/** @description The workflow (wf_…). From a trigger screen a Workflow action must have resumeKey (it resumes a waiting run); to START a workflow on an event, set the workflow's start event with set_code_workflow_start_event (PUT /code/workflows/{id}/start-event) and publish — a start saved here is refused (CM-ERRORS-WORKFLOWS-053). */
	// @DataMember
	// @ApiMember(Description="The workflow (wf_…). From a trigger screen a Workflow action must have resumeKey (it resumes a waiting run); to START a workflow on an event, set the workflow's start event with set_code_workflow_start_event (PUT /code/workflows/{id}/start-event) and publish — a start saved here is refused (CM-ERRORS-WORKFLOWS-053).")
	WorkflowRef *string `json:"workflowRef,omitempty"`
	// @DataMember
	Payload map[string]string `json:"payload,omitempty"`
	/** @description Resume the run of the workflow that waits on this key instead of starting one. May hold @Model.Trigger.* tokens of the event. No waiting run = the trigger run is skipped (no-waiting-run). */
	// @DataMember
	// @ApiMember(Description="Resume the run of the workflow that waits on this key instead of starting one. May hold @Model.Trigger.* tokens of the event. No waiting run = the trigger run is skipped (no-waiting-run).")
	ResumeKey *string `json:"resumeKey,omitempty"`
}

// @DataContract(Namespace="http://codemash.io/types/")
type RequestBase struct {
	/** @description TimeZone */
	// @DataMember
	// @ApiMember(DataType="string", Description="TimeZone", Name="TimeZoneId", ParameterType="header")
	TimeZoneId *string `json:"timeZoneId,omitempty"`
	/** @description The CodeMash API version used to fetch data from the API. If not specified, the last version will be used.  E.g.: v3 */
	// @DataMember
	// @ApiMember(DataType="string", Description="The CodeMash API version used to fetch data from the API. If not specified, the last version will be used.  E.g.: v3", IsRequired=true, Name="version", ParameterType="path")
	Version string `json:"version"`
	/** @description CorrelationId for each request */
	// @DataMember
	// @ApiMember(DataType="string", Description="CorrelationId for each request", Name="CorrelationId", ParameterType="header")
	CorrelationId *string `json:"correlationId,omitempty"`
}

type CodeMashListPaginationRequestBase struct {
	RequestBase
	/** @description ID of your project. Can be passed in a header as norbix-project-id. */
	// @DataMember
	// @ApiMember(DataType="string", Description="ID of your project. Can be passed in a header as norbix-project-id.", IsRequired=true, Name="norbix-project-id", ParameterType="header")
	ProjectId string `json:"projectId"`
	/** @description Target environment for this request (e.g. TEST, STAGING). Optional — when omitted the request runs against PROD. Can be passed in a header as norbix-env. */
	// @DataMember
	// @ApiMember(DataType="string", Description="Target environment for this request (e.g. TEST, STAGING). Optional — when omitted the request runs against PROD. Can be passed in a header as norbix-env.", Name="norbix-env", ParameterType="header")
	Env *string `json:"env,omitempty"`
	/** @description Cursor token — fetch the page AFTER this item. */
	// @DataMember
	// @ApiMember(DataType="string", Description="Cursor token — fetch the page AFTER this item.", Name="startingAfter", ParameterType="query")
	StartingAfter *string `json:"startingAfter,omitempty"`
	/** @description Cursor token — fetch the page BEFORE this item. */
	// @DataMember
	// @ApiMember(DataType="string", Description="Cursor token — fetch the page BEFORE this item.", Name="endingBefore", ParameterType="query")
	EndingBefore *string `json:"endingBefore,omitempty"`
	/** @description Amount of records to return. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="Amount of records to return.", Format="int32", Name="pageSize", ParameterType="query")
	PageSize *int `json:"pageSize,omitempty"`
}

// @DataContract
type GetTriggers struct {
	CodeMashListPaginationRequestBase
	// @DataMember
	SchemaId *string `json:"schemaId,omitempty"`
}

type ErrorDto struct {
	Message    string            `json:"message"`
	ErrorCode  *string           `json:"errorCode,omitempty"`
	Context    map[string]string `json:"context,omitempty"`
	StackTrace []ErrorDto        `json:"stackTrace,omitempty"`
}

type CodeMashResponseStatus struct {
	IsSuccess bool       `json:"isSuccess,omitempty"`
	Errors    []ErrorDto `json:"errors,omitempty"`
}

// @DataContract
type ResponseBase struct {
	// @DataMember
	ResponseStatus CodeMashResponseStatus `json:"responseStatus"`
}

// @DataContract
type GetTriggersResponse struct {
	ResponseBase
}

// @DataContract
type EmailToAllUsersDeliverySettingsDto struct {
	EmailCampaignDeliverySettingsDto
	// @DataMember
	RolesNames []string `json:"rolesNames,omitempty"`
	// @DataMember
	UserTags []string `json:"userTags,omitempty"`
}

// @DataContract
type EmailToAccountUsersDeliverySettingsDto struct {
	EmailCampaignDeliverySettingsDto
	// @DataMember
	UserRecipients []string `json:"userRecipients"`
	// @DataMember
	UserCc []string `json:"userCc,omitempty"`
	// @DataMember
	UserBcc []string `json:"userBcc,omitempty"`
	// @DataMember
	SingleEmailStrategy bool `json:"singleEmailStrategy,omitempty"`
}

// @DataContract
type EmailToUsersDeliverySettingsDto struct {
	EmailCampaignDeliverySettingsDto
	// @DataMember
	UserRecipients []string `json:"userRecipients"`
	// @DataMember
	UserCc []string `json:"userCc,omitempty"`
	// @DataMember
	UserBcc []string `json:"userBcc,omitempty"`
	// @DataMember
	SingleEmailStrategy bool `json:"singleEmailStrategy,omitempty"`
}

// @DataContract
type EmailToEmailAddressesDeliverySettingsDto struct {
	EmailCampaignDeliverySettingsDto
	// @DataMember
	Recipients []string `json:"recipients"`
	// @DataMember
	RecipientsCc []string `json:"recipientsCc,omitempty"`
	// @DataMember
	RecipientsBcc []string `json:"recipientsBcc,omitempty"`
	// @DataMember
	SingleEmailStrategy bool `json:"singleEmailStrategy,omitempty"`
}

// @DataContract
type EmailToCollectionRecordsDeliverySettingsDto struct {
	EmailCampaignDeliverySettingsDto
	// @DataMember
	Fields []string `json:"fields"`
	// @DataMember
	SchemaName string `json:"schemaName"`
	// @DataMember
	FieldType CollectionEmailCampaignRecipientField `json:"fieldType,omitempty"`
	// @DataMember
	RoleNames []string `json:"roleNames,omitempty"`
	// @DataMember
	Languages []string `json:"languages,omitempty"`
	// @DataMember
	RecordIds []string `json:"recordIds,omitempty"`
}

type PushDeviceDeliveryFamily string

const (
	PushDeviceDeliveryFamilyIos     PushDeviceDeliveryFamily = "Ios"
	PushDeviceDeliveryFamilyAndroid                          = "Android"
	PushDeviceDeliveryFamilyChrome                           = "Chrome"
	PushDeviceDeliveryFamilySafari                           = "Safari"
	PushDeviceDeliveryFamilyExpo                             = "Expo"
)

// @DataContract
type PushToAllUsersDeliverySettingsDto struct {
	PushCampaignDeliverySettingsDto
	// @DataMember
	RolesNames []string `json:"rolesNames,omitempty"`
	// @DataMember
	UserTags []string `json:"userTags,omitempty"`
	// @DataMember
	Platforms []PushDeviceDeliveryFamily `json:"platforms,omitempty"`
}

// @DataContract
type PushToUsersDeliverySettingsDto struct {
	PushCampaignDeliverySettingsDto
	// @DataMember
	Recipients []string `json:"recipients"`
}

// @DataContract
type PushToAccountUsersDeliverySettingsDto struct {
	PushCampaignDeliverySettingsDto
	// @DataMember
	Recipients []string `json:"recipients"`
	// @DataMember
	Platforms []PushDeviceDeliveryFamily `json:"platforms,omitempty"`
}

// @DataContract
type PushToCollectionRecordsDeliverySettingsDto struct {
	PushCampaignDeliverySettingsDto
	// @DataMember
	Fields []string `json:"fields"`
	// @DataMember
	FieldType CollectionEmailCampaignRecipientField `json:"fieldType,omitempty"`
	// @DataMember
	SchemaName string `json:"schemaName"`
	// @DataMember
	RoleNames []string `json:"roleNames,omitempty"`
	// @DataMember
	Languages []string `json:"languages,omitempty"`
	// @DataMember
	RecordIds []string `json:"recordIds,omitempty"`
}

// @DataContract
type PushDeviceDeliveryTokenDto struct {
	// @DataMember
	PushDeviceToken string `json:"pushDeviceToken"`
	// @DataMember
	DeliveryFamily PushDeviceDeliveryFamily `json:"deliveryFamily,omitempty"`
}

// @DataContract
type PushToDevicesDeliverySettingsDto struct {
	PushCampaignDeliverySettingsDto
	// @DataMember
	Devices []PushDeviceDeliveryTokenDto `json:"devices"`
}

// @DataContract
type SmsToAllUsersDeliverySettingsDto struct {
	SmsCampaignDeliverySettingsDto
	// @DataMember
	RolesNames []string `json:"rolesNames,omitempty"`
	// @DataMember
	UserTags []string `json:"userTags,omitempty"`
}

// @DataContract
type SmsToUsersDeliverySettingsDto struct {
	SmsCampaignDeliverySettingsDto
	// @DataMember
	Recipients []string `json:"recipients"`
}

// @DataContract
type SmsToAccountUsersDeliverySettingsDto struct {
	SmsCampaignDeliverySettingsDto
	// @DataMember
	Recipients []string `json:"recipients"`
}

// @DataContract
type SmsToCollectionRecordsDeliverySettingsDto struct {
	SmsCampaignDeliverySettingsDto
	// @DataMember
	Fields []string `json:"fields"`
	// @DataMember
	FieldType CollectionEmailCampaignRecipientField `json:"fieldType,omitempty"`
	// @DataMember
	SchemaName string `json:"schemaName"`
	// @DataMember
	RoleNames []string `json:"roleNames,omitempty"`
	// @DataMember
	Languages []string `json:"languages,omitempty"`
	// @DataMember
	RecordIds []string `json:"recordIds,omitempty"`
}

// @DataContract
type SmsToPhoneNumbersDeliverySettingsDto struct {
	SmsCampaignDeliverySettingsDto
	// @DataMember
	PhoneNumbers []string `json:"phoneNumbers"`
}

// @DataContract
type EmailToTriggerSubjectDeliverySettingsDto struct {
	EmailCampaignDeliverySettingsDto
	// @DataMember
	SubjectAuthId *string `json:"subjectAuthId,omitempty"`
	// @DataMember
	SubjectEmail *string `json:"subjectEmail,omitempty"`
	// @DataMember
	SubjectLanguage *string `json:"subjectLanguage,omitempty"`
}

// @DataContract
type PushToTriggerSubjectDeliverySettingsDto struct {
	PushCampaignDeliverySettingsDto
	// @DataMember
	SubjectAuthId *string `json:"subjectAuthId,omitempty"`
	// @DataMember
	SubjectLanguage *string `json:"subjectLanguage,omitempty"`
}

// @DataContract
type SmsToTriggerSubjectDeliverySettingsDto struct {
	SmsCampaignDeliverySettingsDto
	// @DataMember
	SubjectAuthId *string `json:"subjectAuthId,omitempty"`
	// @DataMember
	SubjectPhone *string `json:"subjectPhone,omitempty"`
	// @DataMember
	SubjectLanguage *string `json:"subjectLanguage,omitempty"`
}

// @DataContract
type IntegrationTestResultItemDto struct {
	// @DataMember
	Operation string `json:"operation"`
	// @DataMember
	Result string `json:"result"`
	// @DataMember
	Errors *IReadOnlyList[string] `json:"errors,omitempty"`
	// @DataMember
	Detail *string `json:"detail,omitempty"`
}

type IntegrationDto struct {
	ViewId                            string                         `json:"viewId"`
	IntegrationName                   string                         `json:"integrationName"`
	IsEnabled                         bool                           `json:"isEnabled,omitempty"`
	Env                               *string                        `json:"env,omitempty"`
	LastIntegrationTestAtUtc          *time.Time                     `json:"lastIntegrationTestAtUtc,omitempty"`
	LastIntegrationTestSucceeded      *bool                          `json:"lastIntegrationTestSucceeded,omitempty"`
	LastIntegrationTestErrors         IReadOnlyList[string]          `json:"lastIntegrationTestErrors"`
	LastIntegrationTestSteps          []IntegrationTestResultItemDto `json:"lastIntegrationTestSteps,omitempty"`
	HumanDeliveryConfirmedAtUtc       *time.Time                     `json:"humanDeliveryConfirmedAtUtc,omitempty"`
	RequiresHumanDeliveryConfirmation bool                           `json:"requiresHumanDeliveryConfirmation,omitempty"`
}

type LlmModelOptionDto struct {
	Id               string  `json:"id"`
	DisplayName      string  `json:"displayName"`
	InputCreditRate  float64 `json:"inputCreditRate,omitempty"`
	OutputCreditRate float64 `json:"outputCreditRate,omitempty"`
}

type LlmIntegrationDto struct {
	IntegrationDto
	Provider      LlmProvider         `json:"provider,omitempty"`
	BaseUrl       *string             `json:"baseUrl,omitempty"`
	DefaultModel  *string             `json:"defaultModel,omitempty"`
	IsConfigured  bool                `json:"isConfigured,omitempty"`
	IsSystemOwned bool                `json:"isSystemOwned,omitempty"`
	IsDefault     bool                `json:"isDefault,omitempty"`
	Models        []LlmModelOptionDto `json:"models"`
}

type OpenAiLlmIntegrationDto struct {
	LlmIntegrationDto
}

type AnthropicLlmIntegrationDto struct {
	LlmIntegrationDto
}

type OllamaLlmIntegrationDto struct {
	LlmIntegrationDto
}

type GroqLlmIntegrationDto struct {
	LlmIntegrationDto
}

type GoogleLlmIntegrationDto struct {
	LlmIntegrationDto
}

type MistralLlmIntegrationDto struct {
	LlmIntegrationDto
}

type OpenRouterLlmIntegrationDto struct {
	LlmIntegrationDto
}

type GrokLlmIntegrationDto struct {
	LlmIntegrationDto
}

type McpMetadata struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type McpAuth string

const (
	McpAuthOAuth2 McpAuth = "OAuth2"
	McpAuthApiKey         = "ApiKey"
	McpAuthNone           = "None"
)

type McpIntegrationDto struct {
	IntegrationDto
	Provider      McpProvider  `json:"provider,omitempty"`
	Transport     McpTransport `json:"transport,omitempty"`
	Metadata      McpMetadata  `json:"metadata"`
	IsConfigured  bool         `json:"isConfigured,omitempty"`
	IsSystemOwned bool         `json:"isSystemOwned,omitempty"`
	Command       *string      `json:"command,omitempty"`
	Args          []string     `json:"args,omitempty"`
	ServerUrl     *string      `json:"serverUrl,omitempty"`
	Auth          *McpAuth     `json:"auth,omitempty"`
}

type DockerMcpIntegrationDto struct {
	McpIntegrationDto
}

type GoogleCalendarMcpIntegrationDto struct {
	McpIntegrationDto
}

type ObsidianMcpIntegrationDto struct {
	McpIntegrationDto
}

type CodeIntegrationDto struct {
	IntegrationDto
	Provider CodeProvider `json:"provider,omitempty"`
}

type AwsLambdaKeylessCodeIntegrationDto struct {
	CodeIntegrationDto
	Region   string        `json:"region"`
	RoleArn  string        `json:"roleArn"`
	AuthMode CloudAuthMode `json:"authMode,omitempty"`
}

type AwsLambdaCrossAccountRoleCodeIntegrationDto struct {
	CodeIntegrationDto
	Region     string        `json:"region"`
	RoleArn    string        `json:"roleArn"`
	ExternalId string        `json:"externalId"`
	AuthMode   CloudAuthMode `json:"authMode,omitempty"`
}

type AwsLambdaIamCodeIntegrationDto struct {
	CodeIntegrationDto
	Region   string        `json:"region"`
	AuthMode CloudAuthMode `json:"authMode,omitempty"`
}

type AzureFunctionsCodeIntegrationDto struct {
	CodeIntegrationDto
	FunctionAppName string        `json:"functionAppName"`
	ResourceGroup   *string       `json:"resourceGroup,omitempty"`
	AuthMode        CloudAuthMode `json:"authMode,omitempty"`
	SubscriptionId  *string       `json:"subscriptionId,omitempty"`
	TenantId        *string       `json:"tenantId,omitempty"`
	ClientId        *string       `json:"clientId,omitempty"`
}

type GoogleCloudFunctionsCodeIntegrationDto struct {
	CodeIntegrationDto
	ProjectId           string        `json:"projectId"`
	Region              *string       `json:"region,omitempty"`
	AuthMode            CloudAuthMode `json:"authMode,omitempty"`
	ProjectNumber       *string       `json:"projectNumber,omitempty"`
	PoolId              *string       `json:"poolId,omitempty"`
	ProviderId          *string       `json:"providerId,omitempty"`
	ServiceAccountEmail *string       `json:"serviceAccountEmail,omitempty"`
}

type PaymentsIntegrationConnectionDto struct {
	Provider          string     `json:"provider"`
	AccountId         *string    `json:"accountId,omitempty"`
	AccountName       *string    `json:"accountName,omitempty"`
	ConnectedBy       string     `json:"connectedBy"`
	ConnectedAtUtc    time.Time  `json:"connectedAtUtc,omitempty"`
	IsConnected       bool       `json:"isConnected,omitempty"`
	DisconnectedAtUtc *time.Time `json:"disconnectedAtUtc,omitempty"`
	DisconnectReason  *string    `json:"disconnectReason,omitempty"`
}

type PaymentsIntegrationDto struct {
	IntegrationDto
	GatewayPlatform PaymentGatewayPlatform            `json:"gatewayPlatform,omitempty"`
	Connection      *PaymentsIntegrationConnectionDto `json:"connection,omitempty"`
}

type AdyenPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	MerchantAccount string  `json:"merchantAccount"`
	Environment     string  `json:"environment"`
	WebhookId       *string `json:"webhookId,omitempty"`
}

type AppleInAppPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	WebhookBundleId    *string `json:"webhookBundleId,omitempty"`
	MerchantIdentifier *string `json:"merchantIdentifier,omitempty"`
	MerchantDomain     *string `json:"merchantDomain,omitempty"`
	DisplayName        *string `json:"displayName,omitempty"`
}

type GoogleInAppPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	WebhookPackageName  *string       `json:"webhookPackageName,omitempty"`
	MerchantId          *string       `json:"merchantId,omitempty"`
	MerchantName        *string       `json:"merchantName,omitempty"`
	Gateway             *string       `json:"gateway,omitempty"`
	GatewayMerchantId   *string       `json:"gatewayMerchantId,omitempty"`
	AuthMode            CloudAuthMode `json:"authMode,omitempty"`
	ProjectNumber       *string       `json:"projectNumber,omitempty"`
	PoolId              *string       `json:"poolId,omitempty"`
	ProviderId          *string       `json:"providerId,omitempty"`
	ServiceAccountEmail *string       `json:"serviceAccountEmail,omitempty"`
}

type LemonSqueezyPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	StoreId    string `json:"storeId"`
	IsTestMode bool   `json:"isTestMode,omitempty"`
}

type MolliePaymentIntegrationDto struct {
	PaymentsIntegrationDto
	ProfileId  string `json:"profileId"`
	IsTestMode bool   `json:"isTestMode,omitempty"`
}

type PaddlePaymentIntegrationDto struct {
	PaymentsIntegrationDto
	Environment     string  `json:"environment"`
	ClientSideToken *string `json:"clientSideToken,omitempty"`
}

type PayPalPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	ClientId    string  `json:"clientId"`
	Environment string  `json:"environment"`
	BrandName   *string `json:"brandName,omitempty"`
}

type StripePaymentIntegrationDto struct {
	PaymentsIntegrationDto
	PublishableKey    string  `json:"publishableKey"`
	WebhookEndpointId *string `json:"webhookEndpointId,omitempty"`
	DefaultCurrency   *string `json:"defaultCurrency,omitempty"`
}

type ShopifyPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	ShopDomain string `json:"shopDomain"`
}

type WooCommercePaymentIntegrationDto struct {
	PaymentsIntegrationDto
	StoreUrl string `json:"storeUrl"`
}

type MagentoPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	StoreUrl string `json:"storeUrl"`
}

type BraintreePaymentIntegrationDto struct {
	PaymentsIntegrationDto
	MerchantId  string `json:"merchantId"`
	Environment string `json:"environment"`
}

type AuthorizeNetPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	MerchantLoginId string `json:"merchantLoginId"`
	Environment     string `json:"environment"`
}

type CheckOutComPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	MerchantAccount string `json:"merchantAccount"`
	Environment     string `json:"environment"`
}

type WorldpayPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	MerchantCode string `json:"merchantCode"`
	Environment  string `json:"environment"`
}

type MontonioPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	AccessKey string  `json:"accessKey"`
	IsSandbox bool    `json:"isSandbox,omitempty"`
	Locale    *string `json:"locale,omitempty"`
}

type NeopayPaymentIntegrationDto struct {
	PaymentsIntegrationDto
	ProjectId string  `json:"projectId"`
	IsSandbox bool    `json:"isSandbox,omitempty"`
	Country   *string `json:"country,omitempty"`
	Locale    *string `json:"locale,omitempty"`
}

// @DataContract
type PaymentOrderLineDto struct {
	// @DataMember
	Sku string `json:"sku"`
	// @DataMember
	Title string `json:"title"`
	// @DataMember
	Quantity int `json:"quantity,omitempty"`
	// @DataMember
	UnitAmountMinor int64 `json:"unitAmountMinor,omitempty"`
	// @DataMember
	AmountMinor int64 `json:"amountMinor,omitempty"`
}

// @DataContract
type PaymentOrderCheckoutDto struct {
	// @DataMember
	Attempt int `json:"attempt,omitempty"`
	// @DataMember
	IntegrationId string `json:"integrationId"`
	// @DataMember
	Provider string `json:"provider"`
	// @DataMember
	ProviderOrderId string `json:"providerOrderId"`
	// @DataMember
	ProviderReference string `json:"providerReference"`
	// @DataMember
	PaymentUrl string `json:"paymentUrl"`
	// @DataMember
	Method string `json:"method"`
	// @DataMember
	StartedOnUtc time.Time `json:"startedOnUtc,omitempty"`
	// @DataMember
	ExpiresAtUtc time.Time `json:"expiresAtUtc,omitempty"`
}

// @DataContract
type PaymentOrderDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	BuyerUserId string `json:"buyerUserId"`
	// @DataMember
	MerchantReference string `json:"merchantReference"`
	// @DataMember
	Currency string `json:"currency"`
	// @DataMember
	PriceVersion string `json:"priceVersion"`
	// @DataMember
	Lines []PaymentOrderLineDto `json:"lines"`
	// @DataMember
	TotalMinor int64 `json:"totalMinor,omitempty"`
	// @DataMember
	Metadata map[string]string `json:"metadata"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	CreatedOnUtc time.Time `json:"createdOnUtc,omitempty"`
	// @DataMember
	UpdatedOnUtc time.Time `json:"updatedOnUtc,omitempty"`
	// @DataMember
	Checkouts []PaymentOrderCheckoutDto `json:"checkouts"`
	// @DataMember
	SettledMinor *int64 `json:"settledMinor,omitempty"`
	// @DataMember
	RefundedMinor int64 `json:"refundedMinor,omitempty"`
	// @DataMember
	PaidOnUtc *time.Time `json:"paidOnUtc,omitempty"`
	// @DataMember
	ProviderPaymentId *string `json:"providerPaymentId,omitempty"`
	// @DataMember
	Mismatches []string `json:"mismatches"`
}

type PaymentEventDto struct {
	IntegrationId   string            `json:"integrationId"`
	Provider        string            `json:"provider"`
	ProviderEventId string            `json:"providerEventId"`
	OrderId         *string           `json:"orderId,omitempty"`
	BuyerUserId     *string           `json:"buyerUserId,omitempty"`
	EventName       string            `json:"eventName"`
	Status          string            `json:"status"`
	AmountMinor     *int64            `json:"amountMinor,omitempty"`
	Currency        *string           `json:"currency,omitempty"`
	ExternalIds     map[string]string `json:"externalIds,omitempty"`
	OccurredOn      *time.Time        `json:"occurredOn,omitempty"`
	ReceivedOn      time.Time         `json:"receivedOn,omitempty"`
}

// @DataContract
type PaymentOrderEventDto struct {
	// @DataMember
	OrderEventId string `json:"orderEventId"`
	// @DataMember
	Event string `json:"event"`
	// @DataMember
	From string `json:"from"`
	// @DataMember
	To string `json:"to"`
	// @DataMember
	Reason string `json:"reason"`
	// @DataMember
	Order PaymentOrderDto `json:"order"`
	// @DataMember
	Payment PaymentEventDto `json:"payment"`
}

type MembershipIntegrationDto struct {
	IntegrationDto
	Provider    MembershipProvider `json:"provider,omitempty"`
	CallbackUrl *string            `json:"callbackUrl,omitempty"`
}

type AppleSignInMembershipIntegrationDto struct {
	MembershipIntegrationDto
	TeamId      string `json:"teamId"`
	AppBundleId string `json:"appBundleId"`
	ServiceId   string `json:"serviceId"`
}

type GitHubMembershipIntegrationDto struct {
	MembershipIntegrationDto
	ClientId string `json:"clientId"`
}

type GoogleMembershipIntegrationDto struct {
	MembershipIntegrationDto
	ClientId        string   `json:"clientId"`
	NativeClientIds []string `json:"nativeClientIds"`
}

type MetaMembershipIntegrationDto struct {
	MembershipIntegrationDto
	AppId string `json:"appId"`
}

type MicrosoftMembershipIntegrationDto struct {
	MembershipIntegrationDto
	TenantId string `json:"tenantId"`
	ClientId string `json:"clientId"`
}

type OktaMembershipIntegrationDto struct {
	MembershipIntegrationDto
	Domain   string `json:"domain"`
	ClientId string `json:"clientId"`
}

type XMembershipIntegrationDto struct {
	MembershipIntegrationDto
	ApiKey string `json:"apiKey"`
}

type LoggingIntegrationDto struct {
	IntegrationDto
	Provider LoggingProvider `json:"provider,omitempty"`
}

type AmqpLoggingIntegrationDto struct {
	LoggingIntegrationDto
	Host        string `json:"host"`
	Port        int    `json:"port,omitempty"`
	VirtualHost string `json:"virtualHost"`
	Exchange    string `json:"exchange"`
	RoutingKey  string `json:"routingKey"`
}

type AwsKinesisLoggingIntegrationDto struct {
	LoggingIntegrationDto
	StreamName string `json:"streamName"`
	Region     string `json:"region"`
}

type AwsS3CrossAccountRoleLoggingIntegrationDto struct {
	LoggingIntegrationDto
	BucketName string `json:"bucketName"`
	Region     string `json:"region"`
	RoleArn    string `json:"roleArn"`
	ExternalId string `json:"externalId"`
}

type AwsS3IamLoggingIntegrationDto struct {
	LoggingIntegrationDto
	BucketName string `json:"bucketName"`
	Region     string `json:"region"`
}

type AzureOtelLoggingIntegrationDto struct {
	LoggingIntegrationDto
	EndpointUrl  string `json:"endpointUrl"`
	ResourceName string `json:"resourceName"`
}

type DataDogLoggingIntegrationDto struct {
	LoggingIntegrationDto
	Site        string `json:"site"`
	ServiceName string `json:"serviceName"`
}

type ElasticSearchLoggingIntegrationDto struct {
	LoggingIntegrationDto
	Uri   string `json:"uri"`
	Index string `json:"index"`
}

type InternalKafkaLoggingIntegrationDto struct {
	LoggingIntegrationDto
	BootstrapServers string  `json:"bootstrapServers"`
	Topic            string  `json:"topic"`
	SecurityProtocol *string `json:"securityProtocol,omitempty"`
}

type KafkaLoggingIntegrationDto struct {
	LoggingIntegrationDto
	BootstrapServers string  `json:"bootstrapServers"`
	Topic            string  `json:"topic"`
	SecurityProtocol *string `json:"securityProtocol,omitempty"`
}

type KibanaLoggingIntegrationDto struct {
	LoggingIntegrationDto
	Uri     string  `json:"uri"`
	SpaceId *string `json:"spaceId,omitempty"`
}

type LocalFileLoggingIntegrationDto struct {
	LoggingIntegrationDto
	RootPath *string `json:"rootPath,omitempty"`
}

type MongoDbLoggingIntegrationDto struct {
	LoggingIntegrationDto
	DatabaseName *string `json:"databaseName,omitempty"`
}

type NewRelicLoggingIntegrationDto struct {
	LoggingIntegrationDto
	Region      string `json:"region"`
	ServiceName string `json:"serviceName"`
}

type PrometheusLoggingIntegrationDto struct {
	LoggingIntegrationDto
	EndpointUrl string  `json:"endpointUrl"`
	JobName     *string `json:"jobName,omitempty"`
}

type SplunkLoggingIntegrationDto struct {
	LoggingIntegrationDto
	HecEndpointUrl string `json:"hecEndpointUrl"`
	Index          string `json:"index"`
}

type FilesIntegrationDto struct {
	IntegrationDto
	Provider FileProvider `json:"provider,omitempty"`
}

type AppleICloudFilesIntegrationDto struct {
	FilesIntegrationDto
	ContainerIdentifier string  `json:"containerIdentifier"`
	RelativePath        *string `json:"relativePath,omitempty"`
}

type AwsS3KeylessFilesIntegrationDto struct {
	FilesIntegrationDto
	BucketName string        `json:"bucketName"`
	Region     string        `json:"region"`
	RoleArn    string        `json:"roleArn"`
	AuthMode   CloudAuthMode `json:"authMode,omitempty"`
}

type AwsS3CrossAccountRoleFilesIntegrationDto struct {
	FilesIntegrationDto
	BucketName string        `json:"bucketName"`
	Region     string        `json:"region"`
	RoleArn    string        `json:"roleArn"`
	ExternalId string        `json:"externalId"`
	AuthMode   CloudAuthMode `json:"authMode,omitempty"`
}

type AwsS3IamFilesIntegrationDto struct {
	FilesIntegrationDto
	BucketName string        `json:"bucketName"`
	Region     string        `json:"region"`
	AuthMode   CloudAuthMode `json:"authMode,omitempty"`
}

type AzureBlobFilesIntegrationDto struct {
	FilesIntegrationDto
	BlobName       string        `json:"blobName"`
	AuthMode       CloudAuthMode `json:"authMode,omitempty"`
	StorageAccount *string       `json:"storageAccount,omitempty"`
	TenantId       *string       `json:"tenantId,omitempty"`
	ClientId       *string       `json:"clientId,omitempty"`
}

type DropBoxFilesIntegrationDto struct {
	FilesIntegrationDto
	RootPath *string `json:"rootPath,omitempty"`
}

type FtpFilesIntegrationDto struct {
	FilesIntegrationDto
	Host     string  `json:"host"`
	Port     int     `json:"port,omitempty"`
	RootPath *string `json:"rootPath,omitempty"`
	UseSsl   bool    `json:"useSsl,omitempty"`
}

type GoogleCloudFilesIntegrationDto struct {
	FilesIntegrationDto
	BucketName          string        `json:"bucketName"`
	AuthMode            CloudAuthMode `json:"authMode,omitempty"`
	ProjectNumber       *string       `json:"projectNumber,omitempty"`
	PoolId              *string       `json:"poolId,omitempty"`
	ProviderId          *string       `json:"providerId,omitempty"`
	ServiceAccountEmail *string       `json:"serviceAccountEmail,omitempty"`
}

type GoogleDriveFilesIntegrationDto struct {
	FilesIntegrationDto
	RootFolderId *string `json:"rootFolderId,omitempty"`
}

type LocalFilesIntegrationDto struct {
	FilesIntegrationDto
	RootPath *string `json:"rootPath,omitempty"`
}

type DatabaseIntegrationDto struct {
	IntegrationDto
	Provider         DatabaseProvider `json:"provider,omitempty"`
	IsSystemOwned    bool             `json:"isSystemOwned,omitempty"`
	CanManageIndexes *bool            `json:"canManageIndexes,omitempty"`
}

type MongoDbConnectionStringIntegrationDto struct {
	DatabaseIntegrationDto
	DatabaseName  *string       `json:"databaseName,omitempty"`
	AuthMode      CloudAuthMode `json:"authMode,omitempty"`
	Audience      *string       `json:"audience,omitempty"`
	ProjectViewId *string       `json:"projectViewId,omitempty"`
}

type IntegrationStatus string

const (
	IntegrationStatusUnknown        IntegrationStatus = "Unknown"
	IntegrationStatusPending                          = "Pending"
	IntegrationStatusProvisioning                     = "Provisioning"
	IntegrationStatusActive                           = "Active"
	IntegrationStatusFailed                           = "Failed"
	IntegrationStatusDeprovisioning                   = "Deprovisioning"
)

type MongoDbAtlasFlexManagedIntegrationDto struct {
	DatabaseIntegrationDto
	DatabaseName     *string           `json:"databaseName,omitempty"`
	NorbixRegionCode string            `json:"norbixRegionCode"`
	FlexTierCode     string            `json:"flexTierCode"`
	Status           IntegrationStatus `json:"status,omitempty"`
	AtlasProjectId   *string           `json:"atlasProjectId,omitempty"`
	AtlasClusterName *string           `json:"atlasClusterName,omitempty"`
	FlexClusterId    *string           `json:"flexClusterId,omitempty"`
	FailureReason    *string           `json:"failureReason,omitempty"`
}

type SmsIntegrationDto struct {
	IntegrationDto
	Provider SmsProvider `json:"provider,omitempty"`
}

type BirdSmsIntegrationDto struct {
	SmsIntegrationDto
	Originator string `json:"originator"`
	Region     string `json:"region"`
}

type PlivoSmsIntegrationDto struct {
	SmsIntegrationDto
	AuthId          string `json:"authId"`
	FromPhoneNumber string `json:"fromPhoneNumber"`
}

type SinchSmsIntegrationDto struct {
	SmsIntegrationDto
	ServicePlanId   string `json:"servicePlanId"`
	FromPhoneNumber string `json:"fromPhoneNumber"`
}

type TelesignSmsIntegrationDto struct {
	SmsIntegrationDto
	CustomerId string `json:"customerId"`
	FromSender string `json:"fromSender"`
}

type TelnyxSmsIntegrationDto struct {
	SmsIntegrationDto
	MessagingProfileId string `json:"messagingProfileId"`
	FromPhoneNumber    string `json:"fromPhoneNumber"`
}

type TwilioSmsIntegrationDto struct {
	SmsIntegrationDto
	AccountSid      string `json:"accountSid"`
	FromPhoneNumber string `json:"fromPhoneNumber"`
	// @DataMember
	DeliveryEventsEnabled *bool `json:"deliveryEventsEnabled,omitempty"`
	// @DataMember
	StatusCallbackUrl *string `json:"statusCallbackUrl,omitempty"`
}

type VonageSmsIntegrationDto struct {
	SmsIntegrationDto
	ApiKey     string `json:"apiKey"`
	FromSender string `json:"fromSender"`
}

type FakeSmsIntegrationDto struct {
	SmsIntegrationDto
}

type PushIntegrationDto struct {
	IntegrationDto
	Provider PushProvider `json:"provider,omitempty"`
}

type AndroidFirebasePushIntegrationDto struct {
	PushIntegrationDto
	ProjectId           string        `json:"projectId"`
	ClientEmail         string        `json:"clientEmail"`
	AuthMode            CloudAuthMode `json:"authMode,omitempty"`
	ProjectNumber       *string       `json:"projectNumber,omitempty"`
	PoolId              *string       `json:"poolId,omitempty"`
	ProviderId          *string       `json:"providerId,omitempty"`
	ServiceAccountEmail *string       `json:"serviceAccountEmail,omitempty"`
}

type AppleApnsPushIntegrationDto struct {
	PushIntegrationDto
	TeamId       string  `json:"teamId"`
	AppBundleId  string  `json:"appBundleId"`
	KeyId        *string `json:"keyId,omitempty"`
	IsProduction bool    `json:"isProduction,omitempty"`
}

type ChromePluginPushIntegrationDto struct {
	PushIntegrationDto
	ExtensionId    string  `json:"extensionId"`
	VapidPublicKey string  `json:"vapidPublicKey"`
	Subject        *string `json:"subject,omitempty"`
}

type ChromeWebPushIntegrationDto struct {
	PushIntegrationDto
	VapidPublicKey string  `json:"vapidPublicKey"`
	Subject        *string `json:"subject,omitempty"`
}

type EdgeWebPushIntegrationDto struct {
	PushIntegrationDto
	VapidPublicKey string  `json:"vapidPublicKey"`
	Subject        *string `json:"subject,omitempty"`
}

type FirefoxWebPushIntegrationDto struct {
	PushIntegrationDto
	VapidPublicKey string  `json:"vapidPublicKey"`
	Subject        *string `json:"subject,omitempty"`
}

type SafariPushIntegrationDto struct {
	PushIntegrationDto
	WebsitePushId string `json:"websitePushId"`
}

type FakePushIntegrationDto struct {
	PushIntegrationDto
}

type EmailIntegrationDto struct {
	IntegrationDto
	Provider        EmailProvider `json:"provider,omitempty"`
	EmailAddress    string        `json:"emailAddress"`
	EmailSenderName *string       `json:"emailSenderName,omitempty"`
}

type AwsSesEmailIntegrationDto struct {
	EmailIntegrationDto
	Region                 string  `json:"region"`
	IdentityArn            string  `json:"identityArn"`
	ConfigurationSetName   *string `json:"configurationSetName,omitempty"`
	DeliveryEventsEnabled  *bool   `json:"deliveryEventsEnabled,omitempty"`
	SnsTopicArn            *string `json:"snsTopicArn,omitempty"`
	DeliveryEventsQueueUrl *string `json:"deliveryEventsQueueUrl,omitempty"`
}

type AwsKeylessEmailIntegrationDto struct {
	AwsSesEmailIntegrationDto
	RoleArn  string        `json:"roleArn"`
	AuthMode CloudAuthMode `json:"authMode,omitempty"`
}

type AwsCrossAccountRoleEmailIntegrationDto struct {
	AwsSesEmailIntegrationDto
	RoleArn    string        `json:"roleArn"`
	ExternalId string        `json:"externalId"`
	AuthMode   CloudAuthMode `json:"authMode,omitempty"`
}

type AwsIamEmailIntegrationDto struct {
	AwsSesEmailIntegrationDto
	AuthMode CloudAuthMode `json:"authMode,omitempty"`
}

type MailGunEmailIntegrationDto struct {
	EmailIntegrationDto
	Domain string        `json:"domain"`
	Region MailGunRegion `json:"region,omitempty"`
}

type SendGridEmailIntegrationDto struct {
	EmailIntegrationDto
	DeliveryEventsEnabled *bool   `json:"deliveryEventsEnabled,omitempty"`
	EventWebhookPublicKey *string `json:"eventWebhookPublicKey,omitempty"`
}

type SmtpEmailIntegrationDto struct {
	EmailIntegrationDto
	HostName string `json:"hostName"`
	Port     int    `json:"port,omitempty"`
}

// @DataContract
type AzureCommunicationEmailIntegrationDto struct {
	EmailIntegrationDto
	// @DataMember
	Endpoint string `json:"endpoint"`
	// @DataMember
	DeliveryEventsEnabled *bool `json:"deliveryEventsEnabled,omitempty"`
	// @DataMember
	AuthMode CloudAuthMode `json:"authMode,omitempty"`
	// @DataMember
	TenantId *string `json:"tenantId,omitempty"`
	// @DataMember
	ClientId *string `json:"clientId,omitempty"`
}

type FakeEmailIntegrationDto struct {
	EmailIntegrationDto
}

// @DataContract
type WebhookDestinationDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	DestinationName string `json:"destinationName"`
	// @DataMember
	EndpointUrl string `json:"endpointUrl"`
	// @DataMember
	SelectedEvents IReadOnlyList[string] `json:"selectedEvents"`
	// @DataMember
	ExtraHeaders *IReadOnlyDictionary[string, string] `json:"extraHeaders,omitempty"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
}

type WebhookIntegrationDto struct {
	IntegrationDto
	IsConfigured bool                                 `json:"isConfigured,omitempty"`
	Destinations IReadOnlyList[WebhookDestinationDto] `json:"destinations"`
	ExtraHeaders *IReadOnlyDictionary[string, string] `json:"extraHeaders,omitempty"`
}

type SchedulerTaskType string

const (
	SchedulerTaskTypeEmailCampaign           SchedulerTaskType = "EmailCampaign"
	SchedulerTaskTypePushCampaign                              = "PushCampaign"
	SchedulerTaskTypeSmsCampaign                               = "SmsCampaign"
	SchedulerTaskTypeCodeFunctionalCall                        = "CodeFunctionalCall"
	SchedulerTaskTypeWebhookCall                               = "WebhookCall"
	SchedulerTaskTypeMarketplaceFunctionCall                   = "MarketplaceFunctionCall"
	SchedulerTaskTypeWorkflowCall                              = "WorkflowCall"
)

// @DataContract
type ExecutionIdentitySummaryDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	IsDefault bool `json:"isDefault,omitempty"`
	// @DataMember
	Status string `json:"status"`
}

// @DataContract
type SchedulerTaskDto struct {
	// @DataMember
	ProjectId string `json:"projectId"`
	// @DataMember
	TaskId string `json:"taskId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Cron string `json:"cron"`
	// @DataMember
	Type SchedulerTaskType `json:"type,omitempty"`
	// @DataMember
	PayloadJson string `json:"payloadJson"`
	// @DataMember
	InitiatorId string `json:"initiatorId"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	StopOnError bool `json:"stopOnError,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
	// @DataMember
	CreatedAtUnix *int64 `json:"createdAtUnix,omitempty"`
	// @DataMember
	UpdatedAtUnix *int64 `json:"updatedAtUnix,omitempty"`
	// @DataMember
	EndsAtUnix *int64 `json:"endsAtUnix,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ExecutionIdentity *ExecutionIdentitySummaryDto `json:"executionIdentity,omitempty"`
	// @DataMember
	HasEnded bool `json:"hasEnded,omitempty"`
	// @DataMember
	IsFailing bool `json:"isFailing,omitempty"`
	// @DataMember
	LastFailureReason *string `json:"lastFailureReason,omitempty"`
	// @DataMember
	LastFailedAtUnix *int64 `json:"lastFailedAtUnix,omitempty"`
}

type SchedulerTaskRequest struct {
	Type SchedulerTaskType `json:"type,omitempty"`
}

type EmailCampaignSchedulerTaskRequest struct {
	SchedulerTaskRequest
	Type                  SchedulerTaskType `json:"type,omitempty"`
	Campaign              *interface{}      `json:"campaign,omitempty"`
	DatabaseIntegrationId *string           `json:"databaseIntegrationId,omitempty"`
}

// @DataContract
type IdResponse struct {
	ResponseBase
	// @DataMember
	Id *string `json:"id,omitempty"`
	// @DataMember
	Status *string `json:"status,omitempty"`
	// @DataMember
	Warnings []string `json:"warnings,omitempty"`
}

// @DataContract(Namespace="http://codemash.io/types/")
type CodeMashRequestBase struct {
	RequestBase
	/** @description ID of your project. Can be passed in a header as norbix-project-id. */
	// @DataMember
	// @ApiMember(DataType="string", Description="ID of your project. Can be passed in a header as norbix-project-id.", IsRequired=true, Name="norbix-project-id", ParameterType="header")
	ProjectId string `json:"projectId"`
	/** @description Target environment for this request (e.g. TEST, STAGING). Optional — when omitted the request runs against PROD. Can be passed in a header as norbix-env. */
	// @DataMember
	// @ApiMember(DataType="string", Description="Target environment for this request (e.g. TEST, STAGING). Optional — when omitted the request runs against PROD. Can be passed in a header as norbix-env.", Name="norbix-env", ParameterType="header")
	Env *string `json:"env,omitempty"`
}

/** @description Create SMS campaign */
// @Route("/{version}/notifications/sms/campaigns", "POST")
// @Api(Description="Create SMS campaign")
// @DataContract
type CreateSmsCampaignRequest struct {
	CodeMashRequestBase
	/** @description SMS template id to send — pick one with get_sms_templates. Never invent it. */
	// @DataMember
	// @ApiMember(Description="SMS template id to send — pick one with get_sms_templates. Never invent it.")
	TemplateId string `json:"templateId"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @DataMember
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description SMS provider integration id the campaign sends through — pick one with get_sms_integrations (the project default unless the user named another). Required; never invent it. */
	// @DataMember
	// @ApiMember(Description="SMS provider integration id the campaign sends through — pick one with get_sms_integrations (the project default unless the user named another). Required; never invent it.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
	/** @description Optional language code forcing one template translation for every recipient. */
	// @DataMember
	// @ApiMember(Description="Optional language code forcing one template translation for every recipient.")
	Language *string `json:"language,omitempty"`
	// @DataMember
	InitiatorId *string `json:"initiatorId,omitempty"`
	/** @description Audience type: 'AllUsers' (every project member subscribed to the SMS channel — role-based delivery can address MILLIONS of contacts), 'SpecifiedUsers' (exact member ids), or 'PhoneNumbers' (raw phone numbers). Fill EXACTLY the settings object matching this value. 'Collection' delivery is not available from chat. */
	// @DataMember
	// @ApiMember(Description="Audience type: 'AllUsers' (every project member subscribed to the SMS channel — role-based delivery can address MILLIONS of contacts), 'SpecifiedUsers' (exact member ids), or 'PhoneNumbers' (raw phone numbers). Fill EXACTLY the settings object matching this value. 'Collection' delivery is not available from chat.")
	DeliveryType SmsCampaignRecipientsSourceTypes `json:"deliveryType,omitempty"`
	/** @description For deliveryType 'AllUsers'. JSON object: {"recipientsSourceType":"AllUsers","rolesNames":["authenticated"],"userTags":[],"campaignTime":<unix seconds UTC>}. rolesNames/userTags are optional narrowing filters — verify exact role names with get_roles. */
	// @DataMember
	// @ApiMember(Description="For deliveryType 'AllUsers'. JSON object: {\"recipientsSourceType\":\"AllUsers\",\"rolesNames\":[\"authenticated\"],\"userTags\":[],\"campaignTime\":<unix seconds UTC>}. rolesNames/userTags are optional narrowing filters — verify exact role names with get_roles.")
	AllUsers *SmsToAllUsersDeliverySettingsDto `json:"allUsers,omitempty"`
	/** @description For deliveryType 'SpecifiedUsers'. JSON object: {"recipientsSourceType":"SpecifiedUsers","recipients":[<member ids>],"campaignTime":<unix seconds UTC>}. */
	// @DataMember
	// @ApiMember(Description="For deliveryType 'SpecifiedUsers'. JSON object: {\"recipientsSourceType\":\"SpecifiedUsers\",\"recipients\":[<member ids>],\"campaignTime\":<unix seconds UTC>}.")
	SpecifiedUsers *SmsToUsersDeliverySettingsDto `json:"specifiedUsers,omitempty"`
	/** @description For deliveryType 'AccountUsers'. JSON object: {"recipientsSourceType":"AccountUsers","recipients":[<account owner / team member ids>],"campaignTime":<unix seconds UTC>}. Members without a phone number are skipped. */
	// @DataMember
	// @ApiMember(Description="For deliveryType 'AccountUsers'. JSON object: {\"recipientsSourceType\":\"AccountUsers\",\"recipients\":[<account owner / team member ids>],\"campaignTime\":<unix seconds UTC>}. Members without a phone number are skipped.")
	AccountUsers *SmsToAccountUsersDeliverySettingsDto `json:"accountUsers,omitempty"`
	// @DataMember
	Collection *SmsToCollectionRecordsDeliverySettingsDto `json:"collection,omitempty"`
	/** @description For deliveryType 'PhoneNumbers'. JSON object: {"recipientsSourceType":"PhoneNumbers","phoneNumbers":["+37060000000"],"campaignTime":<unix seconds UTC>}. Numbers in international format. */
	// @DataMember
	// @ApiMember(Description="For deliveryType 'PhoneNumbers'. JSON object: {\"recipientsSourceType\":\"PhoneNumbers\",\"phoneNumbers\":[\"+37060000000\"],\"campaignTime\":<unix seconds UTC>}. Numbers in international format.")
	PhoneNumbers *SmsToPhoneNumbersDeliverySettingsDto `json:"phoneNumbers,omitempty"`
	/** @description Optional. true sends the campaign now (or at a campaignTime sooner than the review window). Without it, a campaign created by an AI tool must be scheduled at least 24 hours ahead for role-based / all-users / collection audiences and at least 1 hour ahead for direct recipient lists, or it is rejected with CM-ERRORS-CAMPAIGNS-017. Set it only when the user explicitly asked to send now. */
	// @DataMember
	// @ApiMember(Description="Optional. true sends the campaign now (or at a campaignTime sooner than the review window). Without it, a campaign created by an AI tool must be scheduled at least 24 hours ahead for role-based / all-users / collection audiences and at least 1 hour ahead for direct recipient lists, or it is rejected with CM-ERRORS-CAMPAIGNS-017. Set it only when the user explicitly asked to send now.")
	SendNow *bool `json:"sendNow,omitempty"`
}

func (CreateSmsCampaignRequest) CreateResponse() (r IdResponse) { return }
func (CreateSmsCampaignRequest) HttpMethod() string             { return "POST" }

type SmsCampaignSchedulerTaskRequest struct {
	SchedulerTaskRequest
	Type                  SchedulerTaskType         `json:"type,omitempty"`
	Campaign              *CreateSmsCampaignRequest `json:"campaign,omitempty"`
	DatabaseIntegrationId *string                   `json:"databaseIntegrationId,omitempty"`
}

type PushCampaignRequest struct {
	Source        PushCampaignRecipientsSourceTypes `json:"source,omitempty"`
	TemplateId    string                            `json:"templateId"`
	IntegrationId *string                           `json:"integrationId,omitempty"`
	Language      *string                           `json:"language,omitempty"`
	InitiatorId   *string                           `json:"initiatorId,omitempty"`
	Notes         *string                           `json:"notes,omitempty"`
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens,omitempty"`
	// @DataMember
	CampaignTime *int64 `json:"campaignTime,omitempty"`
}

type PushCampaignSchedulerTaskRequest struct {
	SchedulerTaskRequest
	Type                  SchedulerTaskType    `json:"type,omitempty"`
	Campaign              *PushCampaignRequest `json:"campaign,omitempty"`
	DatabaseIntegrationId *string              `json:"databaseIntegrationId,omitempty"`
}

type MongoDbAggregateDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	SchemaViewId string `json:"schemaViewId"`
	// @DataMember
	Pipeline string `json:"pipeline"`
	// @DataMember
	JoinedCollections []string `json:"joinedCollections,omitempty"`
}

type MarketplaceTransport string

const (
	MarketplaceTransportMcp      MarketplaceTransport = "Mcp"
	MarketplaceTransportRest                          = "Rest"
	MarketplaceTransportCode                          = "Code"
	MarketplaceTransportInternal                      = "Internal"
	MarketplaceTransportSdk                           = "Sdk"
)

type MarketplaceCategory string

const (
	MarketplaceCategoryOther         MarketplaceCategory = "Other"
	MarketplaceCategoryCrm                               = "Crm"
	MarketplaceCategoryErp                               = "Erp"
	MarketplaceCategoryMarketing                         = "Marketing"
	MarketplaceCategoryCommunication                     = "Communication"
	MarketplaceCategoryProductivity                      = "Productivity"
	MarketplaceCategoryStorage                           = "Storage"
	MarketplaceCategoryAnalytics                         = "Analytics"
	MarketplaceCategoryIdentity                          = "Identity"
	MarketplaceCategoryPayments                          = "Payments"
	MarketplaceCategoryDevTools                          = "DevTools"
	MarketplaceCategoryAi                                = "Ai"
	MarketplaceCategoryFiles                             = "Files"
	MarketplaceCategoryDatabase                          = "Database"
	MarketplaceCategoryCalendar                          = "Calendar"
)

// @DataContract
type MarketplaceValidationStepResultDto struct {
	// @DataMember
	Key string `json:"key"`
	// @DataMember
	Label string `json:"label"`
	// @DataMember
	RequiredForFunctions bool `json:"requiredForFunctions,omitempty"`
	// @DataMember
	Succeeded bool `json:"succeeded,omitempty"`
	// @DataMember
	Skipped bool `json:"skipped,omitempty"`
	// @DataMember
	Message *string `json:"message,omitempty"`
	// @DataMember
	ErrorCode *string `json:"errorCode,omitempty"`
}

// @DataContract
type MarketplaceIntegrationDto struct {
	IntegrationDto
	// @DataMember
	ListingViewId string `json:"listingViewId"`
	// @DataMember
	Transport MarketplaceTransport `json:"transport,omitempty"`
	// @DataMember
	Vendor string `json:"vendor"`
	// @DataMember
	Category MarketplaceCategory `json:"category,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Config IReadOnlyDictionary[string, string] `json:"config"`
	// @DataMember
	LastValidationSteps []MarketplaceValidationStepResultDto `json:"lastValidationSteps,omitempty"`
	// @DataMember
	SignedIn bool `json:"signedIn,omitempty"`
	// @DataMember
	SignedInBy *string `json:"signedInBy,omitempty"`
	// @DataMember
	SignedInAt *time.Time `json:"signedInAt,omitempty"`
	// @DataMember
	TokenExpiresAt *time.Time `json:"tokenExpiresAt,omitempty"`
}

// @DataContract
type MarketplaceFunctionParameterDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Type string `json:"type"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	IsRequired bool `json:"isRequired,omitempty"`
	// @DataMember
	DefaultValue *string `json:"defaultValue,omitempty"`
}

// @DataContract
type MarketplaceFunctionDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	IntegrationViewId string `json:"integrationViewId"`
	// @DataMember
	FunctionKey string `json:"functionKey"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	RequestTemplate *string `json:"requestTemplate,omitempty"`
	// @DataMember
	Arguments map[string]string `json:"arguments"`
	// @DataMember
	Inputs []MarketplaceFunctionParameterDto `json:"inputs"`
	// @DataMember
	MappedTokens []TokenMappingDto `json:"mappedTokens"`
}

type MarketplaceAvailability string

const (
	MarketplaceAvailabilityDevelopment MarketplaceAvailability = "Development"
	MarketplaceAvailabilityStaging                             = "Staging"
	MarketplaceAvailabilityProduction                          = "Production"
)

type MarketplaceListingKind string

const (
	MarketplaceListingKindConnector MarketplaceListingKind = "Connector"
	MarketplaceListingKindWorkflow                         = "Workflow"
)

// @DataContract
type MarketplaceWorkflowReferenceDto struct {
	// @DataMember
	Key string `json:"key"`
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	Label string `json:"label"`
	// @DataMember
	Description *string `json:"description,omitempty"`
}

// @DataContract
type MarketplaceWorkflowTemplateDto struct {
	// @DataMember
	DefinitionJson string `json:"definitionJson"`
	// @DataMember
	References IReadOnlyList[MarketplaceWorkflowReferenceDto] `json:"references"`
}

type MarketplaceFieldType string

const (
	MarketplaceFieldTypeString        MarketplaceFieldType = "String"
	MarketplaceFieldTypeNumber                             = "Number"
	MarketplaceFieldTypeBoolean                            = "Boolean"
	MarketplaceFieldTypeUrl                                = "Url"
	MarketplaceFieldTypeEmail                              = "Email"
	MarketplaceFieldTypeJson                               = "Json"
	MarketplaceFieldTypeMultilineText                      = "MultilineText"
)

// @DataContract
type MarketplaceFieldDefinitionDto struct {
	// @DataMember
	Key string `json:"key"`
	// @DataMember
	Label string `json:"label"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	DocumentationUrl *string `json:"documentationUrl,omitempty"`
	// @DataMember
	Type MarketplaceFieldType `json:"type,omitempty"`
	// @DataMember
	IsRequired bool `json:"isRequired,omitempty"`
	// @DataMember
	DefaultValue *string `json:"defaultValue,omitempty"`
	// @DataMember
	Placeholder *string `json:"placeholder,omitempty"`
	// @DataMember
	ValidationPattern *string `json:"validationPattern,omitempty"`
	// @DataMember
	AllowedValues *IReadOnlyList[string] `json:"allowedValues,omitempty"`
}

// @DataContract
type MarketplaceInstallFormDto struct {
	// @DataMember
	DataSchema string `json:"dataSchema"`
	// @DataMember
	UiSchema string `json:"uiSchema"`
	// @DataMember
	SecretKeys []string `json:"secretKeys"`
}

type MarketplaceParameterLocation string

const (
	MarketplaceParameterLocationBody   MarketplaceParameterLocation = "Body"
	MarketplaceParameterLocationHeader                              = "Header"
	MarketplaceParameterLocationQuery                               = "Query"
	MarketplaceParameterLocationPath                                = "Path"
)

// @DataContract
type MarketplaceParameterSpecDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Location MarketplaceParameterLocation `json:"location,omitempty"`
	// @DataMember
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// @DataMember
	Label *string `json:"label,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	DocumentationUrl *string `json:"documentationUrl,omitempty"`
	// @DataMember
	Type *string `json:"type,omitempty"`
	// @DataMember
	IsRequired bool `json:"isRequired,omitempty"`
}

// @DataContract
type MarketplaceHttpRequestSpecDto struct {
	// @DataMember
	Method string `json:"method"`
	// @DataMember
	PathTemplate string `json:"pathTemplate"`
	// @DataMember
	Parameters IReadOnlyList[MarketplaceParameterSpecDto] `json:"parameters"`
	// @DataMember
	ContentType *string `json:"contentType,omitempty"`
}

// @DataContract
type MarketplaceValidationStepDto struct {
	// @DataMember
	Key string `json:"key"`
	// @DataMember
	Label string `json:"label"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	RequiredForFunctions bool `json:"requiredForFunctions,omitempty"`
	// @DataMember
	Probe *MarketplaceHttpRequestSpecDto `json:"probe,omitempty"`
	// @DataMember
	AuthKinds []string `json:"authKinds,omitempty"`
}

type MarketplaceFormKind string

const (
	MarketplaceFormKindGeneric        MarketplaceFormKind = "Generic"
	MarketplaceFormKindDatabaseQuery                      = "DatabaseQuery"
	MarketplaceFormKindDatabaseWrite                      = "DatabaseWrite"
	MarketplaceFormKindMessage                            = "Message"
	MarketplaceFormKindPrompt                             = "Prompt"
	MarketplaceFormKindWeb                                = "Web"
	MarketplaceFormKindMembershipUser                     = "MembershipUser"
	MarketplaceFormKindDocument                           = "Document"
)

// @DataContract
type MarketplaceFunctionDefinitionDto struct {
	// @DataMember
	DefinitionId *string `json:"definitionId,omitempty"`
	// @DataMember
	FunctionKey string `json:"functionKey"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Group *string `json:"group,omitempty"`
	// @DataMember
	FormKind MarketplaceFormKind `json:"formKind,omitempty"`
	// @DataMember
	Inputs IReadOnlyList[MarketplaceFunctionParameterDto] `json:"inputs"`
	// @DataMember
	Parameters IReadOnlyList[MarketplaceFunctionParameterDto] `json:"parameters"`
	// @DataMember
	RequestSchema *string `json:"requestSchema,omitempty"`
	// @DataMember
	RequestTemplate *string `json:"requestTemplate,omitempty"`
	// @DataMember
	Request *MarketplaceHttpRequestSpecDto `json:"request,omitempty"`
	// @DataMember
	DefaultTokenMappings []TokenMappingDto `json:"defaultTokenMappings"`
}

// @DataContract
type MarketplaceListingDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	Slug string `json:"slug"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	Vendor string `json:"vendor"`
	// @DataMember
	Category MarketplaceCategory `json:"category,omitempty"`
	// @DataMember
	Transport MarketplaceTransport `json:"transport,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	IconUrl *string `json:"iconUrl,omitempty"`
	// @DataMember
	DocumentationUrl *string `json:"documentationUrl,omitempty"`
	// @DataMember
	VideoUrl *string `json:"videoUrl,omitempty"`
	// @DataMember
	Availability MarketplaceAvailability `json:"availability,omitempty"`
	// @DataMember
	ConnectSteps IReadOnlyList[string] `json:"connectSteps"`
	// @DataMember
	OAuthRedirectUrl *string `json:"oAuthRedirectUrl,omitempty"`
	// @DataMember
	OAuthSignIn bool `json:"oAuthSignIn,omitempty"`
	// @DataMember
	OAuthInstallAppReady *bool `json:"oAuthInstallAppReady,omitempty"`
	// @DataMember
	Kind MarketplaceListingKind `json:"kind,omitempty"`
	// @DataMember
	Workflow *MarketplaceWorkflowTemplateDto `json:"workflow,omitempty"`
	// @DataMember
	IsOfficial bool `json:"isOfficial,omitempty"`
	// @DataMember
	Tags IReadOnlyList[string] `json:"tags"`
	// @DataMember
	SpecVersion int `json:"specVersion,omitempty"`
	// @DataMember
	ConfigFields IReadOnlyList[MarketplaceFieldDefinitionDto] `json:"configFields"`
	// @DataMember
	SecretFields IReadOnlyList[MarketplaceFieldDefinitionDto] `json:"secretFields"`
	// @DataMember
	InstallForm *MarketplaceInstallFormDto `json:"installForm,omitempty"`
	// @DataMember
	ValidationSteps IReadOnlyList[MarketplaceValidationStepDto] `json:"validationSteps"`
	// @DataMember
	Functions IReadOnlyList[MarketplaceFunctionDefinitionDto] `json:"functions"`
}

type AdminPortalModuleDto struct {
	Key         string `json:"key"`
	DisplayName string `json:"displayName"`
	Enabled     bool   `json:"enabled,omitempty"`
}

type AiChatEntryWireDto struct {
	Kind                 string     `json:"kind"`
	Id                   string     `json:"id"`
	Seq                  int64      `json:"seq,omitempty"`
	AtUtc                time.Time  `json:"atUtc,omitempty"`
	RefEntryId           *string    `json:"refEntryId,omitempty"`
	WorkItemId           *string    `json:"workItemId,omitempty"`
	Feedback             *string    `json:"feedback,omitempty"`
	FeedbackAtUtc        *time.Time `json:"feedbackAtUtc,omitempty"`
	FeedbackByUserAuthId *string    `json:"feedbackByUserAuthId,omitempty"`
}

type AiChatEntryAttachmentWireDto struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type UserMessageEntryWireDto struct {
	AiChatEntryWireDto
	Kind        string                         `json:"kind"`
	Text        string                         `json:"text"`
	Attachments []AiChatEntryAttachmentWireDto `json:"attachments"`
}

type AiChatEntrySourceWireDto struct {
	Kind          string   `json:"kind"`
	RequirementId *string  `json:"requirementId,omitempty"`
	SessionId     *string  `json:"sessionId,omitempty"`
	EntryId       *string  `json:"entryId,omitempty"`
	EntrySeq      *int64   `json:"entrySeq,omitempty"`
	ArtifactId    *string  `json:"artifactId,omitempty"`
	Label         *string  `json:"label,omitempty"`
	Step          *int     `json:"step,omitempty"`
	Number        *int     `json:"number,omitempty"`
	SourceKind    *string  `json:"sourceKind,omitempty"`
	SourceId      *string  `json:"sourceId,omitempty"`
	Score         *float64 `json:"score,omitempty"`
	Cited         *bool    `json:"cited,omitempty"`
}

type AssistantTextEntryWireDto struct {
	AiChatEntryWireDto
	Kind        string                     `json:"kind"`
	Text        string                     `json:"text"`
	IsStreaming bool                       `json:"isStreaming,omitempty"`
	Sources     []AiChatEntrySourceWireDto `json:"sources"`
}

type AiChatQuestionOptionWireDto struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type AiChatQuestionWireDto struct {
	Id            string                        `json:"id"`
	Text          string                        `json:"text"`
	Options       []AiChatQuestionOptionWireDto `json:"options"`
	Default       *string                       `json:"default,omitempty"`
	AllowFreeText bool                          `json:"allowFreeText,omitempty"`
}

type AiChatGateResultWireDto struct {
	Class                  string   `json:"class"`
	Reason                 string   `json:"reason"`
	AffectedRequirementIds []string `json:"affectedRequirementIds"`
}

type AssistantQuestionEntryWireDto struct {
	AiChatEntryWireDto
	Kind      string                   `json:"kind"`
	Questions []AiChatQuestionWireDto  `json:"questions"`
	Status    string                   `json:"status"`
	Scope     string                   `json:"scope"`
	Gate      *AiChatGateResultWireDto `json:"gate,omitempty"`
}

type UserAnswerEntryWireDto struct {
	AiChatEntryWireDto
	Kind    string            `json:"kind"`
	Answers map[string]string `json:"answers"`
}

type AiChatPlanStepInputsWireDto struct {
	Artifacts    []string `json:"artifacts"`
	Requirements []string `json:"requirements"`
}

type AiChatPlanStepDoneCheckWireDto struct {
	Check    string `json:"check"`
	ArgsJson string `json:"argsJson"`
}

type AiChatPlanStepLoopWireDto struct {
	MaxIterations *int `json:"maxIterations,omitempty"`
	MaxToolCalls  int  `json:"maxToolCalls,omitempty"`
}

type AiChatPlanStepWireDto struct {
	N          int                              `json:"n,omitempty"`
	Tool       string                           `json:"tool"`
	Title      string                           `json:"title"`
	Goal       *string                          `json:"goal,omitempty"`
	Inputs     AiChatPlanStepInputsWireDto      `json:"inputs"`
	DependsOn  []int                            `json:"dependsOn"`
	Replaces   *int                             `json:"replaces,omitempty"`
	Done       []AiChatPlanStepDoneCheckWireDto `json:"done"`
	Loop       AiChatPlanStepLoopWireDto        `json:"loop"`
	Difficulty *int                             `json:"difficulty,omitempty"`
}

type PlanEntryWireDto struct {
	AiChatEntryWireDto
	Kind             string                   `json:"kind"`
	Goal             string                   `json:"goal"`
	Steps            []AiChatPlanStepWireDto  `json:"steps"`
	Status           string                   `json:"status"`
	Gate             *AiChatGateResultWireDto `json:"gate,omitempty"`
	Difficulty       *int                     `json:"difficulty,omitempty"`
	DifficultyReason *string                  `json:"difficultyReason,omitempty"`
	DeltaOf          *string                  `json:"deltaOf,omitempty"`
}

type UserDecisionEntryWireDto struct {
	AiChatEntryWireDto
	Kind     string  `json:"kind"`
	Decision string  `json:"decision"`
	Comment  *string `json:"comment,omitempty"`
}

type AiChatStepLogLineWireDto struct {
	Seq    int     `json:"seq,omitempty"`
	Tool   string  `json:"tool"`
	Agent  *string `json:"agent,omitempty"`
	Status string  `json:"status"`
	Detail *string `json:"detail,omitempty"`
}

type RunStepEntryWireDto struct {
	AiChatEntryWireDto
	Kind          string                     `json:"kind"`
	N             int                        `json:"n,omitempty"`
	Tool          string                     `json:"tool"`
	Title         string                     `json:"title"`
	Status        string                     `json:"status"`
	ResultSummary *string                    `json:"resultSummary,omitempty"`
	Error         *string                    `json:"error,omitempty"`
	Log           []AiChatStepLogLineWireDto `json:"log"`
}

type ActionPendingEntryWireDto struct {
	AiChatEntryWireDto
	Kind          string `json:"kind"`
	Tool          string `json:"tool"`
	ArgumentsJson string `json:"argumentsJson"`
	Status        string `json:"status"`
}

type NoticeEntryWireDto struct {
	AiChatEntryWireDto
	Kind  string `json:"kind"`
	Text  string `json:"text"`
	Level string `json:"level"`
}

type ConversationSnapshotEntryWireDto struct {
	AiChatEntryWireDto
	Kind          string `json:"kind"`
	SnapshotId    string `json:"snapshotId"`
	CoversUpToSeq int64  `json:"coversUpToSeq,omitempty"`
}

type CodeFunctionSource string

const (
	CodeFunctionSourceDatabase   CodeFunctionSource = "Database"
	CodeFunctionSourceMembership                    = "Membership"
	CodeFunctionSourceFiles                         = "Files"
	CodeFunctionSourcePayments                      = "Payments"
	CodeFunctionSourceAi                            = "Ai"
	CodeFunctionSourceScheduler                     = "Scheduler"
	CodeFunctionSourceManual                        = "Manual"
	CodeFunctionSourceWorkflow                      = "Workflow"
)

type CodeFunctionCallerKind string

const (
	CodeFunctionCallerKindUser   CodeFunctionCallerKind = "User"
	CodeFunctionCallerKindApiKey                        = "ApiKey"
	CodeFunctionCallerKindSystem                        = "System"
)

// @DataContract
type CodeFunctionCallerDto struct {
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	Email *string `json:"email,omitempty"`
	// @DataMember
	Kind CodeFunctionCallerKind `json:"kind,omitempty"`
}

// @DataContract
type CodeFunctionRunAsDto struct {
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	AccessToken *string `json:"accessToken,omitempty"`
	// @DataMember
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

// @DataContract
type CodeFunctionContextDto struct {
	// @DataMember
	AccountId string `json:"accountId"`
	// @DataMember
	ProjectId string `json:"projectId"`
	// @DataMember
	Environment string `json:"environment"`
	// @DataMember
	Region *string `json:"region,omitempty"`
	// @DataMember
	HubUrl string `json:"hubUrl"`
	// @DataMember
	ApiUrl string `json:"apiUrl"`
	// @DataMember
	EchoUrl string `json:"echoUrl"`
	// @DataMember
	TriggerId *string `json:"triggerId,omitempty"`
	// @DataMember
	TaskId *string `json:"taskId,omitempty"`
	// @DataMember
	CorrelationId *string `json:"correlationId,omitempty"`
	// @DataMember
	Caller *CodeFunctionCallerDto `json:"caller,omitempty"`
	// @DataMember
	RunAs *CodeFunctionRunAsDto `json:"runAs,omitempty"`
	// @DataMember
	WorkflowId *string `json:"workflowId,omitempty"`
	// @DataMember
	RunId *string `json:"runId,omitempty"`
	// @DataMember
	StepId *string `json:"stepId,omitempty"`
}

type ResourceKindDto string

const (
	ResourceKindDtoContact         ResourceKindDto = "contact"
	ResourceKindDtoDocument                        = "document"
	ResourceKindDtoFile                            = "file"
	ResourceKindDtoPaymentCustomer                 = "paymentCustomer"
	ResourceKindDtoOrder                           = "order"
	ResourceKindDtoPayment                         = "payment"
	ResourceKindDtoProduct                         = "product"
	ResourceKindDtoIntegration                     = "integration"
)

type ResourceRefDto struct {
	ProjectId     string          `json:"projectId"`
	IntegrationId *string         `json:"integrationId,omitempty"`
	Kind          ResourceKindDto `json:"kind,omitempty"`
}

type DocumentRefDto struct {
	ResourceRefDto
	Kind                  ResourceKindDto `json:"kind,omitempty"`
	DatabaseIntegrationId string          `json:"databaseIntegrationId"`
	SchemaId              string          `json:"schemaId"`
	ExternalId            string          `json:"externalId"`
}

// @DataContract
type DatabaseRecordsBatchDto struct {
	// @DataMember
	Ids []string `json:"ids"`
	// @DataMember
	Count int64 `json:"count,omitempty"`
	// @DataMember
	Truncated bool `json:"truncated,omitempty"`
	// @DataMember
	Documents []map[string]interface{} `json:"documents,omitempty"`
}

// @DataContract
type DatabaseRecordChangeDto struct {
	// @DataMember
	Collection string `json:"collection"`
	// @DataMember
	SchemaId string `json:"schemaId"`
	// @DataMember
	SchemaVersion *int `json:"schemaVersion,omitempty"`
	// @DataMember
	RecordId *string `json:"recordId,omitempty"`
	// @DataMember
	Old map[string]interface{} `json:"old,omitempty"`
	// @DataMember
	New map[string]interface{} `json:"new,omitempty"`
	// @DataMember
	Truncated bool `json:"truncated,omitempty"`
	// @DataMember
	OldRef *DocumentRefDto `json:"oldRef,omitempty"`
	// @DataMember
	NewRef *DocumentRefDto `json:"newRef,omitempty"`
	// @DataMember
	Records *DatabaseRecordsBatchDto `json:"records,omitempty"`
}

// @DataContract
type UserChangeDto struct {
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	Old map[string]interface{} `json:"old,omitempty"`
	// @DataMember
	New map[string]interface{} `json:"new,omitempty"`
}

// @DataContract
type FileChangeDto struct {
	// @DataMember
	Old map[string]interface{} `json:"old,omitempty"`
	// @DataMember
	New map[string]interface{} `json:"new,omitempty"`
	// @DataMember
	Path *string `json:"path,omitempty"`
}

// @DataContract
type PaymentFactDto struct {
	// @DataMember
	IntegrationId string `json:"integrationId"`
	// @DataMember
	Provider string `json:"provider"`
	// @DataMember
	ProviderEventId string `json:"providerEventId"`
	// @DataMember
	OrderId *string `json:"orderId,omitempty"`
	// @DataMember
	EventName string `json:"eventName"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	AmountMinor *int64 `json:"amountMinor,omitempty"`
	// @DataMember
	Currency *string `json:"currency,omitempty"`
	// @DataMember
	ExternalIds map[string]string `json:"externalIds,omitempty"`
	// @DataMember
	OccurredOn *time.Time `json:"occurredOn,omitempty"`
	// @DataMember
	ReceivedOn time.Time `json:"receivedOn,omitempty"`
}

// @DataContract
type AiUsageEventDto struct {
	// @DataMember
	Payload map[string]interface{} `json:"payload"`
	// @DataMember
	TargetUserId *string `json:"targetUserId,omitempty"`
}

// @DataContract
type ScheduledTaskInfoDto struct {
	// @DataMember
	TaskId string `json:"taskId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	FiredAt time.Time `json:"firedAt,omitempty"`
}

// @DataContract
type MarketplaceFunctionCallDto struct {
	// @DataMember
	FunctionId string `json:"functionId"`
	// @DataMember
	FunctionKey string `json:"functionKey"`
	// @DataMember
	IntegrationId string `json:"integrationId"`
	// @DataMember
	Payload map[string]interface{} `json:"payload"`
}

// @DataContract
type WorkflowStepInfoDto struct {
	// @DataMember
	WorkflowId string `json:"workflowId"`
	// @DataMember
	RunId string `json:"runId"`
	// @DataMember
	StepId string `json:"stepId"`
	// @DataMember
	Version *int `json:"version,omitempty"`
	// @DataMember
	Request map[string]interface{} `json:"request,omitempty"`
}

// @DataContract
type CodeFunctionDataDto struct {
	// @DataMember
	Database *DatabaseRecordChangeDto `json:"database,omitempty"`
	// @DataMember
	User *UserChangeDto `json:"user,omitempty"`
	// @DataMember
	File *FileChangeDto `json:"file,omitempty"`
	// @DataMember
	Payment *PaymentFactDto `json:"payment,omitempty"`
	// @DataMember
	Order *PaymentOrderEventDto `json:"order,omitempty"`
	// @DataMember
	Ai *AiUsageEventDto `json:"ai,omitempty"`
	// @DataMember
	Task *ScheduledTaskInfoDto `json:"task,omitempty"`
	// @DataMember
	Payload map[string]interface{} `json:"payload,omitempty"`
	// @DataMember
	Marketplace *MarketplaceFunctionCallDto `json:"marketplace,omitempty"`
	// @DataMember
	Workflow *WorkflowStepInfoDto `json:"workflow,omitempty"`
}

// @DataContract
type CodeFunctionEventDto struct {
	// @DataMember
	SpecVersion string `json:"specVersion"`
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	EventId string `json:"eventId"`
	// @DataMember
	Event string `json:"event"`
	// @DataMember
	Source CodeFunctionSource `json:"source,omitempty"`
	// @DataMember
	CreatedOn time.Time `json:"createdOn,omitempty"`
	// @DataMember
	Context CodeFunctionContextDto `json:"context"`
	// @DataMember
	Data CodeFunctionDataDto `json:"data"`
	// @DataMember
	Config map[string]interface{} `json:"config,omitempty"`
}

type FakeCodeIntegrationDto struct {
	CodeIntegrationDto
}

type FakeCodeIntegrationRequest struct {
	CodeIntegrationRequest
	Provider CodeProvider `json:"provider,omitempty"`
}

type CodeFunctionSchedulerTaskRequest struct {
	SchedulerTaskRequest
	Type           SchedulerTaskType  `json:"type,omitempty"`
	FunctionRef    *FunctionRefDto    `json:"functionRef,omitempty"`
	InvocationType CodeInvocationType `json:"invocationType,omitempty"`
	Config         *string            `json:"config,omitempty"`
	MappedTokens   []TokenMappingDto  `json:"mappedTokens,omitempty"`
}

type MarketplaceFunctionSchedulerTaskRequest struct {
	SchedulerTaskRequest
	Type       SchedulerTaskType `json:"type,omitempty"`
	FunctionId *string           `json:"functionId,omitempty"`
	Payload    map[string]string `json:"payload,omitempty"`
}

type WorkflowSchedulerTaskRequest struct {
	SchedulerTaskRequest
	Type        SchedulerTaskType `json:"type,omitempty"`
	WorkflowRef *string           `json:"workflowRef,omitempty"`
	Payload     map[string]string `json:"payload,omitempty"`
}

type AwsCloudWatchLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider  LoggingProvider `json:"provider,omitempty"`
	Region    string          `json:"region"`
	LogGroup  string          `json:"logGroup"`
	LogStream string          `json:"logStream"`
	/** @description Keyless (the default when omitted; no stored secret) or AccessKey (a stored IAM access key, less secure). */
	// @ApiMember(Description="Keyless (the default when omitted; no stored secret) or AccessKey (a stored IAM access key, less secure).")
	AuthMode *CloudAuthMode `json:"authMode,omitempty"`
	/** @description Keyless: the ARN of the role that trusts this integration's Norbix token (arn:aws:iam::<account>:role/<name>). */
	// @ApiMember(Description="Keyless: the ARN of the role that trusts this integration's Norbix token (arn:aws:iam::<account>:role/<name>).")
	RoleArn *string `json:"roleArn,omitempty"`
	/** @description AccessKey: the IAM access key id. */
	// @ApiMember(Description="AccessKey: the IAM access key id.")
	AccessKey *string `json:"accessKey,omitempty"`
	/** @description AccessKey: the IAM secret access key. */
	// @ApiMember(Description="AccessKey: the IAM secret access key.")
	SecretKey *string `json:"secretKey,omitempty"`
	/** @description AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise). */
	// @ApiMember(Description="AccessKey: true = I accept that Norbix stores this long-lived secret (required with AuthMode AccessKey; may be omitted otherwise).")
	AcceptKeyRisk *bool `json:"acceptKeyRisk,omitempty"`
}

type AwsCloudWatchLoggingIntegrationDto struct {
	LoggingIntegrationDto
	Region    string        `json:"region"`
	LogGroup  string        `json:"logGroup"`
	LogStream string        `json:"logStream"`
	AuthMode  CloudAuthMode `json:"authMode,omitempty"`
	RoleArn   *string       `json:"roleArn,omitempty"`
}

type AzureMonitorLogsLoggingIntegrationRequest struct {
	LoggingIntegrationRequest
	Provider LoggingProvider `json:"provider,omitempty"`
	/** @description Keyless, or omit it. This destination has no other mode. */
	// @ApiMember(Description="Keyless, or omit it. This destination has no other mode.")
	AuthMode *CloudAuthMode `json:"authMode,omitempty"`
	/** @description The Entra tenant id of the managed identity. */
	// @ApiMember(Description="The Entra tenant id of the managed identity.")
	TenantId *string `json:"tenantId,omitempty"`
	/** @description The managed identity's client id. */
	// @ApiMember(Description="The managed identity's client id.")
	ClientId *string `json:"clientId,omitempty"`
	/** @description The data collection rule's logs ingestion endpoint or a data collection endpoint: https://<name>.ingest.monitor.azure.com. */
	// @ApiMember(Description="The data collection rule's logs ingestion endpoint or a data collection endpoint: https://<name>.ingest.monitor.azure.com.")
	IngestionEndpoint *string `json:"ingestionEndpoint,omitempty"`
	/** @description The data collection rule's immutable id: dcr- and 32 hex digits. */
	// @ApiMember(Description="The data collection rule's immutable id: dcr- and 32 hex digits.")
	DataCollectionRuleId *string `json:"dataCollectionRuleId,omitempty"`
	/** @description The rule's stream: Custom-<table>_CL. */
	// @ApiMember(Description="The rule's stream: Custom-<table>_CL.")
	StreamName *string `json:"streamName,omitempty"`
}

type AzureMonitorLogsLoggingIntegrationDto struct {
	LoggingIntegrationDto
	IngestionEndpoint    string        `json:"ingestionEndpoint"`
	DataCollectionRuleId string        `json:"dataCollectionRuleId"`
	StreamName           string        `json:"streamName"`
	TenantId             string        `json:"tenantId"`
	ClientId             string        `json:"clientId"`
	AuthMode             CloudAuthMode `json:"authMode,omitempty"`
}

// @DataContract
type QuickConnectProviderDto struct {
	// @DataMember
	Module string `json:"module"`
	// @DataMember
	Provider string `json:"provider"`
	// @DataMember
	Available bool `json:"available,omitempty"`
	// @DataMember
	CallbackKind string `json:"callbackKind"`
	// @DataMember
	RequiredInputs []string `json:"requiredInputs"`
	// @DataMember
	Modes []string `json:"modes"`
	// @DataMember
	RedirectUrl string `json:"redirectUrl"`
	// @DataMember
	PlatformWebhookUrls []string `json:"platformWebhookUrls"`
}

// @DataContract
type QuickConnectTargetDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Detail *string `json:"detail,omitempty"`
}

type JsonSchemaFieldDto struct {
	// @DataMember
	FieldName string `json:"fieldName"`
}

type StringFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Format *string `json:"format,omitempty"`
	// @DataMember
	Pattern *string `json:"pattern,omitempty"`
	// @DataMember
	MinLength *int `json:"minLength,omitempty"`
	// @DataMember
	MaxLength *int `json:"maxLength,omitempty"`
	// @DataMember
	TranslateOptions *IReadOnlyDictionary[string, string] `json:"translateOptions,omitempty"`
	// @DataMember
	Default *string `json:"default,omitempty"`
	// @DataMember
	Unique *bool `json:"unique,omitempty"`
}

type DecimalFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Minimum *float64 `json:"minimum,omitempty"`
	// @DataMember
	Maximum *float64 `json:"maximum,omitempty"`
	// @DataMember
	MultipleOf *float64 `json:"multipleOf,omitempty"`
	// @DataMember
	Default *float64 `json:"default,omitempty"`
	// @DataMember
	Unique *bool `json:"unique,omitempty"`
}

type CurrencyDefaultDto struct {
	// @DataMember
	Value float64 `json:"value,omitempty"`
	// @DataMember
	Currency string `json:"currency"`
}

type CurrencyFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	AllowedCurrencies *IReadOnlyList[string] `json:"allowedCurrencies,omitempty"`
	// @DataMember
	MultipleOf *float64 `json:"multipleOf,omitempty"`
	// @DataMember
	Minimum *float64 `json:"minimum,omitempty"`
	// @DataMember
	Maximum *float64 `json:"maximum,omitempty"`
	// @DataMember
	Default *CurrencyDefaultDto `json:"default,omitempty"`
}

type BooleanFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Default *bool `json:"default,omitempty"`
}

type DateFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Minimum *int64 `json:"minimum,omitempty"`
	// @DataMember
	Maximum *int64 `json:"maximum,omitempty"`
	// @DataMember
	Default *int64 `json:"default,omitempty"`
}

type IntegerFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Minimum *int64 `json:"minimum,omitempty"`
	// @DataMember
	Maximum *int64 `json:"maximum,omitempty"`
	// @DataMember
	Default *int64 `json:"default,omitempty"`
	// @DataMember
	Unique *bool `json:"unique,omitempty"`
}

type GeolocationFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	AllowedTypes *IReadOnlyList[string] `json:"allowedTypes,omitempty"`
}

type TagsFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	MinItems *int `json:"minItems,omitempty"`
	// @DataMember
	MaxItems *int `json:"maxItems,omitempty"`
	// @DataMember
	Default *IReadOnlyList[string] `json:"default,omitempty"`
}

type FileFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Storages *IReadOnlyList[string] `json:"storages,omitempty"`
	// @DataMember
	MinItems *int `json:"minItems,omitempty"`
	// @DataMember
	MaxItems *int `json:"maxItems,omitempty"`
	// @DataMember
	AllowedFileType *string `json:"allowedFileType,omitempty"`
	// @DataMember
	MaxSizeMb *float64 `json:"maxSizeMb,omitempty"`
}

type TaxonomySelectionFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	TaxonomyId *string `json:"taxonomyId,omitempty"`
	// @DataMember
	Multiple bool `json:"multiple,omitempty"`
	// @DataMember
	DisplayField *string `json:"displayField,omitempty"`
}

type CollectionSelectionFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	CollectionId *string `json:"collectionId,omitempty"`
	// @DataMember
	DisplayField *string `json:"displayField,omitempty"`
	// @DataMember
	Multiple bool `json:"multiple,omitempty"`
}

type UserSelectionFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Multiple bool `json:"multiple,omitempty"`
	// @DataMember
	DisplayField *string `json:"displayField,omitempty"`
}

type RoleSelectionFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Multiple bool `json:"multiple,omitempty"`
	// @DataMember
	DisplayField *string `json:"displayField,omitempty"`
}

type EnumSelectionFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Values *IReadOnlyList[string] `json:"values,omitempty"`
	// @DataMember
	Multiple bool `json:"multiple,omitempty"`
	// @DataMember
	Default *IReadOnlyList[string] `json:"default,omitempty"`
}

type ObjectFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Properties IReadOnlyList[interface{}] `json:"properties"`
	// @DataMember
	Required *IReadOnlyList[string] `json:"required,omitempty"`
}

type ArrayFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	Items interface{} `json:"items"`
	// @DataMember
	MinItems *int `json:"minItems,omitempty"`
	// @DataMember
	MaxItems *int `json:"maxItems,omitempty"`
	// @DataMember
	UniqueItems *bool `json:"uniqueItems,omitempty"`
}

type JsonFieldDto struct {
	JsonSchemaFieldDto
	// @DataMember
	MaxBytes *int `json:"maxBytes,omitempty"`
}

type ManagedServiceBundle string

const (
	ManagedServiceBundleStarter ManagedServiceBundle = "Starter"
	ManagedServiceBundleGrowth                       = "Growth"
	ManagedServiceBundleScale                        = "Scale"
)

type SubscriptionBillingPeriod string

const (
	SubscriptionBillingPeriodMonthly SubscriptionBillingPeriod = "Monthly"
	SubscriptionBillingPeriodAnnual                            = "Annual"
)

type SubscriptionType string

const (
	SubscriptionTypeManagedService SubscriptionType = "ManagedService"
	SubscriptionTypeLicense                         = "License"
)

// @DataContract
type TagDescriptionDto struct {
	// @DataMember
	Title string `json:"title"`
	// @DataMember
	Description *string `json:"description,omitempty"`
}

// @DataContract
type TagTranslationDto struct {
	// @DataMember
	Language string `json:"language"`
	// @DataMember
	Content TagDescriptionDto `json:"content"`
}

// @DataContract
type TagDefinitionBaseDto struct {
	// @DataMember
	Tag string `json:"tag"`
	// @DataMember
	Translations []TagTranslationDto `json:"translations"`
}

// @DataContract
type GroupDefinitionDto struct {
	TagDefinitionBaseDto
}

type DeliveryChannel string

const (
	DeliveryChannelEmail        DeliveryChannel = "Email"
	DeliveryChannelPush                         = "Push"
	DeliveryChannelSms                          = "Sms"
	DeliveryChannelWebPush                      = "WebPush"
	DeliveryChannelInApp                        = "InApp"
	DeliveryChannelChatBot                      = "ChatBot"
	DeliveryChannelChatPlatform                 = "ChatPlatform"
)

// @DataContract
type TagDefinitionDto struct {
	TagDefinitionBaseDto
	// @DataMember
	DefaultDelivery map[DeliveryChannel]bool `json:"defaultDelivery"`
}

// @DataContract
type PromotionIntegrationChoiceDto struct {
	/** @description The SOURCE integration id (int_…), as listed in the preview's integrations[].id. */
	// @DataMember
	// @ApiMember(Description="The SOURCE integration id (int_…), as listed in the preview's integrations[].id.", IsRequired=true)
	Id string `json:"id"`
	/** @description 'seed' = copy the integration (with its secret) into the target; 'skip' = leave it out; 'map' = point the promoted content at an existing target integration of the same module (mapToId). */
	// @DataMember
	// @ApiMember(Description="'seed' = copy the integration (with its secret) into the target; 'skip' = leave it out; 'map' = point the promoted content at an existing target integration of the same module (mapToId).", IsRequired=true)
	Action string `json:"action"`
	/** @description Only for 'map': the TARGET integration id (same module), from the preview's integrations[].targets[].id. */
	// @DataMember
	// @ApiMember(Description="Only for 'map': the TARGET integration id (same module), from the preview's integrations[].targets[].id.")
	MapToId *string `json:"mapToId,omitempty"`
}

type ProjectHealthSeverity string

const (
	ProjectHealthSeverityWarning ProjectHealthSeverity = "Warning"
	ProjectHealthSeverityError                         = "Error"
)

// @Flags()
type ApplicationModule int

const (
	ApplicationModuleAccount      ApplicationModule = 0
	ApplicationModuleMembership   ApplicationModule = 1
	ApplicationModuleDatabase     ApplicationModule = 2
	ApplicationModuleFiles        ApplicationModule = 4
	ApplicationModuleCode         ApplicationModule = 8
	ApplicationModuleEmail        ApplicationModule = 16
	ApplicationModulePush         ApplicationModule = 32
	ApplicationModulePayment      ApplicationModule = 64
	ApplicationModuleScheduler    ApplicationModule = 128
	ApplicationModuleLogging      ApplicationModule = 256
	ApplicationModuleServerEvents ApplicationModule = 512
	ApplicationModuleAi           ApplicationModule = 1024
	ApplicationModuleSms          ApplicationModule = 2048
	ApplicationModuleProject      ApplicationModule = 4096
	ApplicationModuleCompliance   ApplicationModule = 8192
	ApplicationModuleContacts     ApplicationModule = 16384
	ApplicationModuleMarketplace  ApplicationModule = 32768
	ApplicationModuleDiagnostics  ApplicationModule = 65536
)

// @DataContract
type AiPlanModelDto struct {
	// @DataMember
	LlmIntegrationId string `json:"llmIntegrationId"`
	// @DataMember
	Model *string `json:"model,omitempty"`
}

type AiPlanQuotaUnit string

const (
	AiPlanQuotaUnitNone    AiPlanQuotaUnit = "None"
	AiPlanQuotaUnitCredits                 = "Credits"
	AiPlanQuotaUnitTokens                  = "Tokens"
)

// @DataContract
type AiPlanFeaturesDto struct {
	// @DataMember
	Attachments bool `json:"attachments,omitempty"`
	// @DataMember
	Memory bool `json:"memory,omitempty"`
}

// @DataContract
type AiPlanDto struct {
	// @DataMember
	Id *string `json:"id,omitempty"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	AllowedAssistantIds []string `json:"allowedAssistantIds"`
	// @DataMember
	AllowedModels []AiPlanModelDto `json:"allowedModels"`
	// @DataMember
	QuotaUnit AiPlanQuotaUnit `json:"quotaUnit,omitempty"`
	// @DataMember
	MonthlyQuota int64 `json:"monthlyQuota,omitempty"`
	// @DataMember
	Features AiPlanFeaturesDto `json:"features"`
	// @DataMember
	QuotaReachedMessage *string `json:"quotaReachedMessage,omitempty"`
}

// @DataContract
type AiPlanRoleAssignmentDto struct {
	// @DataMember
	RoleId string `json:"roleId"`
	// @DataMember
	PlanId string `json:"planId"`
}

type ProjectAiAssistantRequestBase struct {
	CodeMashRequestBase
	/** @description Name shown to end users. Required, at most 100 characters, unique in the project. */
	// @ApiMember(Description="Name shown to end users. Required, at most 100 characters, unique in the project.")
	Name *string `json:"name,omitempty"`
	/** @description First message end users see. Public. At most 2 000 characters. */
	// @ApiMember(Description="First message end users see. Public. At most 2 000 characters.")
	WelcomeMessage *string `json:"welcomeMessage,omitempty"`
	/** @description Instructions for the model. Never shown to end users. At most 20 000 characters. */
	// @ApiMember(Description="Instructions for the model. Never shown to end users. At most 20 000 characters.")
	SystemPrompt *string `json:"systemPrompt,omitempty"`
	/** @description Own-scope toolsets the assistant may use: own:records (the user's own database records), own:profile (their profile), own:preferences (their marketing preferences), own:knowledge (the assistant may search the user's own and the project-wide knowledge). Any other name is refused. */
	// @ApiMember(Description="Own-scope toolsets the assistant may use: own:records (the user's own database records), own:profile (their profile), own:preferences (their marketing preferences), own:knowledge (the assistant may search the user's own and the project-wide knowledge). Any other name is refused.")
	Toolsets []string `json:"toolsets,omitempty"`
	/** @description The assistant's own LLM integration id (int_…). Empty = the project's default LLM. */
	// @ApiMember(Description="The assistant's own LLM integration id (int_…). Empty = the project's default LLM.")
	LlmIntegrationId *string `json:"llmIntegrationId,omitempty"`
	/** @description Model name. Empty = the integration's default model. */
	// @ApiMember(Description="Model name. Empty = the integration's default model.")
	Model *string `json:"model,omitempty"`
	/** @description True to let the assistant remember facts about the end user across chats. */
	// @ApiMember(Description="True to let the assistant remember facts about the end user across chats.")
	MemoryEnabled bool `json:"memoryEnabled,omitempty"`
	/** @description Knowledge the assistant retrieves from before each answer and cites as [n]: record (records of schemas with embed on), file (uploaded files, when the project embeds them), message (the user's earlier chats, assistants with memory). Empty = no automatic retrieval. */
	// @ApiMember(Description="Knowledge the assistant retrieves from before each answer and cites as [n]: record (records of schemas with embed on), file (uploaded files, when the project embeds them), message (the user's earlier chats, assistants with memory). Empty = no automatic retrieval.")
	RagSourceIds []string `json:"ragSourceIds,omitempty"`
	/** @description Best relevance (0–1) below which the answer says the knowledge does not match strongly. Empty = 0.5; 0 = never. */
	// @ApiMember(Description="Best relevance (0–1) below which the answer says the knowledge does not match strongly. Empty = 0.5; 0 = never.")
	WeakMatchThreshold *float64 `json:"weakMatchThreshold,omitempty"`
	/** @description AI plan (quota) id. Optional. */
	// @ApiMember(Description="AI plan (quota) id. Optional.")
	PlanId *string `json:"planId,omitempty"`
	/** @description True to make this the project's default assistant; the previous default stops being default. */
	// @ApiMember(Description="True to make this the project's default assistant; the previous default stops being default.")
	IsDefault bool `json:"isDefault,omitempty"`
}

type TeamMemberRoleInput struct {
	/** @description Account role id (acc_…_nr_…) or its template id (GUID), as get_account_team_roles lists it. */
	// @ApiMember(Description="Account role id (acc_…_nr_…) or its template id (GUID), as get_account_team_roles lists it.", IsRequired=true)
	RoleId string `json:"roleId"`
	/** @description Environment names the role applies in, e.g. ["TEST"]. Empty or omitted = every environment. */
	// @ApiMember(Description="Environment names the role applies in, e.g. [\"TEST\"]. Empty or omitted = every environment.")
	Environments []string `json:"environments,omitempty"`
	/** @description Project ids (pr_…) the role applies to. Empty or omitted = every project. Not allowed on the Account Administrator role. */
	// @ApiMember(Description="Project ids (pr_…) the role applies to. Empty or omitted = every project. Not allowed on the Account Administrator role.")
	Projects []string `json:"projects,omitempty"`
}

// @DataContract
type AiProjectRoleIdsDto struct {
	// @DataMember
	ProjectId string `json:"projectId"`
	// @DataMember
	RoleIds []string `json:"roleIds"`
}

// @DataContract
type RoleEnvironmentsDto struct {
	// @DataMember
	RoleId string `json:"roleId"`
	// @DataMember
	Environments []string `json:"environments"`
}

type Gender string

const (
	GenderMale   Gender = "Male"
	GenderFemale        = "Female"
	GenderOther         = "Other"
)

type MarketingBlockReason string

const (
	MarketingBlockReasonUnspecified  MarketingBlockReason = "Unspecified"
	MarketingBlockReasonUnsubscribed                      = "Unsubscribed"
	MarketingBlockReasonComplaint                         = "Complaint"
	MarketingBlockReasonHardBounce                        = "HardBounce"
	MarketingBlockReasonInvalidEmail                      = "InvalidEmail"
	MarketingBlockReasonAdminBlock                        = "AdminBlock"
)

type UserGeneralInfoDto struct {
	Phone                     *string                `json:"phone,omitempty"`
	PrimaryEmail              *string                `json:"primaryEmail,omitempty"`
	DisplayName               *string                `json:"displayName,omitempty"`
	FirstName                 *string                `json:"firstName,omitempty"`
	LastName                  *string                `json:"lastName,omitempty"`
	FullName                  *string                `json:"fullName,omitempty"`
	AddressLine1              *string                `json:"addressLine1,omitempty"`
	AddressLine2              *string                `json:"addressLine2,omitempty"`
	Country                   *string                `json:"country,omitempty"`
	City                      *string                `json:"city,omitempty"`
	State                     *string                `json:"state,omitempty"`
	PostalCode                *string                `json:"postalCode,omitempty"`
	Company                   *string                `json:"company,omitempty"`
	Gender                    *Gender                `json:"gender,omitempty"`
	BirthDate                 *int64                 `json:"birthDate,omitempty"`
	TimeZone                  *string                `json:"timeZone,omitempty"`
	Language                  *string                `json:"language,omitempty"`
	BlockAllMarketingMessages bool                   `json:"blockAllMarketingMessages,omitempty"`
	BlockedTags               map[string][]string    `json:"blockedTags,omitempty"`
	BlockReasons              []MarketingBlockReason `json:"blockReasons,omitempty"`
	ExtraMetadata             *string                `json:"extraMetadata,omitempty"`
	Notes                     *string                `json:"notes,omitempty"`
}

// @DataContract
type ImportUserRowDto struct {
	// @DataMember(Name="email")
	Email *string `json:"email,omitempty"`
	// @DataMember(Name="userName")
	UserName *string `json:"userName,omitempty"`
	// @DataMember(Name="userGeneralInfo")
	UserGeneralInfo *UserGeneralInfoDto `json:"userGeneralInfo,omitempty"`
	// @DataMember(Name="marketingOptIn")
	MarketingOptIn *bool `json:"marketingOptIn,omitempty"`
	// @DataMember(Name="roles")
	Roles []string `json:"roles,omitempty"`
	// @DataMember(Name="createdOn")
	CreatedOn *int64 `json:"createdOn,omitempty"`
	// @DataMember(Name="hashFormat")
	HashFormat *string `json:"hashFormat,omitempty"`
	// @DataMember(Name="passwordHash")
	PasswordHash *string `json:"passwordHash,omitempty"`
	// @DataMember(Name="passwordSalt")
	PasswordSalt *string `json:"passwordSalt,omitempty"`
}

// @DataContract
type DeleteTrigger struct {
	CodeMashRequestBase
	// @DataMember
	TriggerId string `json:"triggerId"`
	// @DataMember
	TriggerType TriggerType `json:"triggerType,omitempty"`
	// @DataMember
	SchemaId *string `json:"schemaId,omitempty"`
}

// @DataContract
type DisableTrigger struct {
	CodeMashRequestBase
	// @DataMember
	TriggerId string `json:"triggerId"`
	// @DataMember
	TriggerType TriggerType `json:"triggerType,omitempty"`
	// @DataMember
	SchemaId *string `json:"schemaId,omitempty"`
}

// @DataContract
type EnableTrigger struct {
	CodeMashRequestBase
	// @DataMember
	TriggerId string `json:"triggerId"`
	// @DataMember
	TriggerType TriggerType `json:"triggerType,omitempty"`
	// @DataMember
	SchemaId *string `json:"schemaId,omitempty"`
}

type GetTrigger struct {
	CodeMashRequestBase
	Id       string  `json:"id"`
	SchemaId *string `json:"schemaId,omitempty"`
}

// @DataContract
type SaveTrigger struct {
	CodeMashRequestBase
	// @DataMember
	Trigger interface{} `json:"trigger"`
}

// @DataContract
type MembershipTokenTranslationDto struct {
	// @DataMember
	Language string `json:"language"`
	// @DataMember
	Value string `json:"value"`
}

// @DataContract
type MembershipTokenBindingDto struct {
	// @DataMember
	Token string `json:"token"`
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	Value *string `json:"value,omitempty"`
	// @DataMember
	Translations []MembershipTokenTranslationDto `json:"translations,omitempty"`
}

type CursorArgs struct {
	Field string `json:"field"`
	Order int    `json:"order,omitempty"`
}

type PagingArgs struct {
	CursorArgs    *CursorArgs `json:"cursorArgs,omitempty"`
	PageSize      *int        `json:"pageSize,omitempty"`
	StartingAfter *string     `json:"startingAfter,omitempty"`
	EndingBefore  *string     `json:"endingBefore,omitempty"`
}

type SchemaUniqueIndexDto struct {
	// @DataMember
	Fields []string `json:"fields"`
}

type SchemaSettingsDto struct {
	// @DataMember
	SoftDelete bool `json:"softDelete,omitempty"`
	// @DataMember
	HasRecordOwner bool `json:"hasRecordOwner,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	UniqueIndexes []SchemaUniqueIndexDto `json:"uniqueIndexes,omitempty"`
	// @DataMember
	EndUserOwnRecords *bool `json:"endUserOwnRecords,omitempty"`
}

type SchemaEmbedSettingsDto struct {
	// @DataMember
	Enabled bool `json:"enabled,omitempty"`
	// @DataMember
	Fields []string `json:"fields"`
	// @DataMember
	EmbeddingIntegrationId *string `json:"embeddingIntegrationId,omitempty"`
	// @DataMember
	PerUser bool `json:"perUser,omitempty"`
}

type SchemaListColumnDto struct {
	// @DataMember
	Field string `json:"field"`
	// @DataMember
	Primary bool `json:"primary,omitempty"`
	// @DataMember
	LinkReference bool `json:"linkReference,omitempty"`
}

type SchemaListSortDto struct {
	// @DataMember
	Field string `json:"field"`
	// @DataMember
	Order int `json:"order,omitempty"`
}

type SchemaListSettingsDto struct {
	// @DataMember
	Columns []SchemaListColumnDto `json:"columns"`
	// @DataMember
	DefaultSort *SchemaListSortDto `json:"defaultSort,omitempty"`
	// @DataMember
	Filters []string `json:"filters"`
}

// @DataContract
type EmailValidationProvider string

const (
	EmailValidationProviderZeroBounce      EmailValidationProvider = "ZeroBounce"
	EmailValidationProviderNeverBounce                             = "NeverBounce"
	EmailValidationProviderBouncer                                 = "Bouncer"
	EmailValidationProviderMailgunValidate                         = "MailgunValidate"
)

type EmailValidationIntegrationRequest struct {
	IntegrationId   *string                 `json:"integrationId,omitempty"`
	Provider        EmailValidationProvider `json:"provider,omitempty"`
	IntegrationName string                  `json:"integrationName"`
	IsEnabled       *bool                   `json:"isEnabled,omitempty"`
}

type SaveEmailTemplate struct {
	CodeMashRequestBase
	/** @description The display name of the email template. */
	// @ApiMember(Description="The display name of the email template.", IsRequired=true)
	TemplateName string `json:"templateName"`
	/** @description Optional free-text description of what the template is used for. */
	// @ApiMember(Description="Optional free-text description of what the template is used for.")
	Description *string `json:"description,omitempty"`
	/** @description The communication channel the template is intended for (e.g. Transactional, Marketing). */
	// @ApiMember(Description="The communication channel the template is intended for (e.g. Transactional, Marketing).")
	CommunicationChannel CommunicationChannel `json:"communicationChannel,omitempty"`
	/** @description Optional tags to organize/filter the template by. */
	// @ApiMember(Description="Optional tags to organize/filter the template by.")
	Tags []string `json:"tags,omitempty"`
	/** @description Optional static file attachments to send with every email using this template. */
	// @DataMember
	// @ApiMember(Description="Optional static file attachments to send with every email using this template.")
	StaticAttachments []FileResourceRefDto `json:"staticAttachments,omitempty"`
	/** @description The per-language content translations (subject/body) for this template. */
	// @ApiMember(Description="The per-language content translations (subject/body) for this template.", IsRequired=true)
	Translations []EmailMessageTranslationDto `json:"translations"`
}

// @DataContract
type TranslationDto struct {
	// @DataMember
	Language string `json:"language"`
	// @DataMember
	Content string `json:"content"`
}

// @DataContract
type EmailClickDto struct {
	/** @description The nblid value from the clicked link's query string. */
	// @DataMember
	// @ApiMember(Description="The nblid value from the clicked link's query string.", IsRequired=true)
	Nblid string `json:"nblid"`
	/** @description Optional. The page that was opened (kept on the click, at most 2048 characters). */
	// @DataMember
	// @ApiMember(Description="Optional. The page that was opened (kept on the click, at most 2048 characters).")
	Url *string `json:"url,omitempty"`
	/** @description Optional. When the link was opened (UTC; a time with no zone is taken as UTC). Default: now. The same nblid, url and time sent again is recorded once; with no time, a link already clicked is not recorded again. */
	// @DataMember
	// @ApiMember(Description="Optional. When the link was opened (UTC; a time with no zone is taken as UTC). Default: now. The same nblid, url and time sent again is recorded once; with no time, a link already clicked is not recorded again.")
	ClickedAt *time.Time `json:"clickedAt,omitempty"`
	/** @description Optional. The browser's user agent. A known mail scanner or bot is flagged suspected-scanner. */
	// @DataMember
	// @ApiMember(Description="Optional. The browser's user agent. A known mail scanner or bot is flagged suspected-scanner.")
	UserAgent *string `json:"userAgent,omitempty"`
}

type SaveSmsTemplate struct {
	CodeMashRequestBase
	/** @description Display name for the SMS template. */
	// @ApiMember(Description="Display name for the SMS template.", IsRequired=true)
	TemplateName string `json:"templateName"`
	/** @description Optional free-text description of the template's purpose. */
	// @ApiMember(Description="Optional free-text description of the template's purpose.")
	Description *string `json:"description,omitempty"`
	/** @description Whether this template is Transactional or Marketing SMS. */
	// @ApiMember(Description="Whether this template is Transactional or Marketing SMS.", IsRequired=true)
	CommunicationChannel CommunicationChannel `json:"communicationChannel"`
	/** @description Optional tags to organize/filter templates. */
	// @ApiMember(Description="Optional tags to organize/filter templates.")
	Tags []string `json:"tags,omitempty"`
	/** @description The template's per-language translations (each with its own SMS body). */
	// @ApiMember(Description="The template's per-language translations (each with its own SMS body).", IsRequired=true)
	Translations []SmsMessageTranslationDto `json:"translations"`
}

// @DataContract
type WorkflowStartEventDto struct {
	/** @description database | membership | files | payments | ai. */
	// @DataMember
	// @ApiMember(Description="database | membership | files | payments | ai.", IsRequired=true)
	Source string `json:"source"`
	/** @description The event name, e.g. database.record.inserted, database.record.updated, membership.user.registered, files.file.uploaded, payments.order.paid. */
	// @DataMember
	// @ApiMember(Description="The event name, e.g. database.record.inserted, database.record.updated, membership.user.registered, files.file.uploaded, payments.order.paid.", IsRequired=true)
	Event string `json:"event"`
	/** @description Database only: the collection (schema unique name). */
	// @DataMember
	// @ApiMember(Description="Database only: the collection (schema unique name).")
	Schema *string `json:"schema,omitempty"`
	/** @description Optional sandbox code that must return true for a run to start (like a trigger's pre-execute code). */
	// @DataMember
	// @ApiMember(Description="Optional sandbox code that must return true for a run to start (like a trigger's pre-execute code).")
	Condition *string `json:"condition,omitempty"`
}

// @DataContract
type WorkflowStepRetryDto struct {
	/** @description 0–10 automatic retries. */
	// @DataMember
	// @ApiMember(Description="0–10 automatic retries.")
	Count int `json:"count,omitempty"`
	/** @description 1–3600 seconds before the first retry, doubled per attempt. */
	// @DataMember
	// @ApiMember(Description="1–3600 seconds before the first retry, doubled per attempt.")
	BackoffSeconds int `json:"backoffSeconds,omitempty"`
}

// @DataContract
type WorkflowOnErrorDto struct {
	/** @description fail | continue | goto */
	// @DataMember
	// @ApiMember(Description="fail | continue | goto", IsRequired=true)
	Action string `json:"action"`
	/** @description goto: the step to jump to. */
	// @DataMember
	// @ApiMember(Description="goto: the step to jump to.")
	Goto *string `json:"goto,omitempty"`
}

// @DataContract
type WorkflowStepDto struct {
	/** @description ^[A-Za-z_][A-Za-z0-9_]{0,63}$, unique in the definition. */
	// @DataMember
	// @ApiMember(Description="^[A-Za-z_][A-Za-z0-9_]{0,63}$, unique in the definition.", IsRequired=true)
	Id string `json:"id"`
	/** @description email.send | sms.send | push.send | code.invoke | webhook.call | sse.publish | marketplace.invoke | condition | transform | log | delay | wait | parallel | join | workflow.start | database.find | database.insert | database.update | database.replace | database.delete | ai.invoke | foreach */
	// @DataMember
	// @ApiMember(Description="email.send | sms.send | push.send | code.invoke | webhook.call | sse.publish | marketplace.invoke | condition | transform | log | delay | wait | parallel | join | workflow.start | database.find | database.insert | database.update | database.replace | database.delete | ai.invoke | foreach", IsRequired=true)
	Kind string `json:"kind"`
	// @DataMember
	Name *string `json:"name,omitempty"`
	/** @description The step after this one; absent = the branch ends. */
	// @DataMember
	// @ApiMember(Description="The step after this one; absent = the branch ends.")
	Next *string `json:"next,omitempty"`
	/** @description condition: the step when the expression is true. */
	// @DataMember
	// @ApiMember(Description="condition: the step when the expression is true.")
	Then *string `json:"then,omitempty"`
	/** @description condition: the step when the expression is false. */
	// @DataMember
	// @ApiMember(Description="condition: the step when the expression is false.")
	Else *string `json:"else,omitempty"`
	/** @description wait (approval): the step when rejected; absent = the branch ends. */
	// @DataMember
	// @ApiMember(Description="wait (approval): the step when rejected; absent = the branch ends.")
	Rejected *string `json:"rejected,omitempty"`
	/** @description wait: the step when the wait times out; absent = the run fails (-022). */
	// @DataMember
	// @ApiMember(Description="wait: the step when the wait times out; absent = the run fails (-022).")
	OnTimeout *string `json:"onTimeout,omitempty"`
	/** @description The earlier steps whose output this step also uses, beside its input (the output of the step it was reached from, @Model.Input): step ids. The step reads each as @Model.Steps.<id>.Output; the run keeps every step's output, so nothing has to be carried along. */
	// @DataMember
	// @ApiMember(Description="The earlier steps whose output this step also uses, beside its input (the output of the step it was reached from, @Model.Input): step ids. The step reads each as @Model.Steps.<id>.Output; the run keeps every step's output, so nothing has to be carried along.")
	Uses []string `json:"uses,omitempty"`
	// @DataMember
	Retry *WorkflowStepRetryDto `json:"retry,omitempty"`
	/** @description A step still running after it is failed with reason=timeout (default 300, cap 3600). */
	// @DataMember
	// @ApiMember(Description="A step still running after it is failed with reason=timeout (default 300, cap 3600).")
	TimeoutSeconds *int `json:"timeoutSeconds,omitempty"`
	// @DataMember
	OnError *WorkflowOnErrorDto `json:"onError,omitempty"`
	/** @description Action kinds: the trigger action body (type may be left out — the kind implies it). */
	// @DataMember
	// @ApiMember(Description="Action kinds: the trigger action body (type may be left out — the kind implies it).")
	Action map[string]interface{} `json:"action,omitempty"`
	/** @description Flow kinds: expression | level, message, meta | seconds, until | mode, key, inputs, assignees, timeoutSeconds, notify | branches, join | mode | workflowRef, payload, wait, timeoutSeconds | items, body, concurrency. One assignees entry is a usr_ id, a @Model.* binding, or a rule: role:<name or id>, tag:<name>, the two joined with '+', or teamrole:<name>. */
	// @DataMember
	// @ApiMember(Description="Flow kinds: expression | level, message, meta | seconds, until | mode, key, inputs, assignees, timeoutSeconds, notify | branches, join | mode | workflowRef, payload, wait, timeoutSeconds | items, body, concurrency. One assignees entry is a usr_ id, a @Model.* binding, or a rule: role:<name or id>, tag:<name>, the two joined with '+', or teamrole:<name>.")
	Config map[string]interface{} `json:"config,omitempty"`
}

// @DataContract
type WorkflowLimitsDto struct {
	/** @description Step executions per run; default 200, cap 5000. */
	// @DataMember
	// @ApiMember(Description="Step executions per run; default 200, cap 5000.")
	MaxStepRuns *int `json:"maxStepRuns,omitempty"`
	/** @description Wall-clock from start, including parked time; default 604800 (7 days), cap 31536000 (one year). */
	// @DataMember
	// @ApiMember(Description="Wall-clock from start, including parked time; default 604800 (7 days), cap 31536000 (one year).")
	MaxDurationSeconds *int `json:"maxDurationSeconds,omitempty"`
	/** @description The longest one delay / wait may park; default 604800 (7 days), cap 31536000 (one year). A signed resume link still lives at most 7 days, so a longer wait is answered in the dashboard, the CLI or an SDK. */
	// @DataMember
	// @ApiMember(Description="The longest one delay / wait may park; default 604800 (7 days), cap 31536000 (one year). A signed resume link still lives at most 7 days, so a longer wait is answered in the dashboard, the CLI or an SDK.")
	MaxWaitSeconds *int `json:"maxWaitSeconds,omitempty"`
	/** @description Branch heads per parallel; default 10, cap 20. */
	// @DataMember
	// @ApiMember(Description="Branch heads per parallel; default 10, cap 20.")
	MaxParallelBranches *int `json:"maxParallelBranches,omitempty"`
	/** @description Nesting of workflow.start and trigger-started descendants; default 3, cap 5. */
	// @DataMember
	// @ApiMember(Description="Nesting of workflow.start and trigger-started descendants; default 3, cap 5.")
	MaxDepth *int `json:"maxDepth,omitempty"`
	/** @description Elements one foreach accepts; a longer list fails the step. Default 100, cap 1000. */
	// @DataMember
	// @ApiMember(Description="Elements one foreach accepts; a longer list fails the step. Default 100, cap 1000.")
	MaxForeachItems *int `json:"maxForeachItems,omitempty"`
	/** @description Elements of one foreach queued or running at once; default 5, cap 20. */
	// @DataMember
	// @ApiMember(Description="Elements of one foreach queued or running at once; default 5, cap 20.")
	MaxForeachConcurrency *int `json:"maxForeachConcurrency,omitempty"`
}

// @DataContract
type WorkflowDefinitionDto struct {
	/** @description Optional: the version of this shape; absent = "1". */
	// @DataMember
	// @ApiMember(Description="Optional: the version of this shape; absent = \"1\".")
	SchemaVersion string `json:"schemaVersion"`
	/** @description wf_… — absent on the first save, required on an update. */
	// @DataMember
	// @ApiMember(Description="wf_… — absent on the first save, required on an update.")
	WorkflowId *string `json:"workflowId,omitempty"`
	/** @description 1–120 characters. */
	// @DataMember
	// @ApiMember(Description="1–120 characters.", IsRequired=true)
	Name string `json:"name"`
	/** @description Up to 2 000 characters. */
	// @DataMember
	// @ApiMember(Description="Up to 2 000 characters.")
	Description *string `json:"description,omitempty"`
	/** @description Read-only: the published version number (null on a draft). Ignored on save. */
	// @DataMember
	// @ApiMember(Description="Read-only: the published version number (null on a draft). Ignored on save.")
	Version *int `json:"version,omitempty"`
	/** @description Read-only on save (use the enable / disable routes). */
	// @DataMember
	// @ApiMember(Description="Read-only on save (use the enable / disable routes).")
	IsEnabled bool `json:"isEnabled,omitempty"`
	/** @description usr_… — the service user every step runs as (the execution identity). Optional: absent = the env's default identity "Project triggers"; the caller then needs what every step needs. Naming another one needs membership:assign on it. */
	// @DataMember
	// @ApiMember(Description="usr_… — the service user every step runs as (the execution identity). Optional: absent = the env's default identity \"Project triggers\"; the caller then needs what every step needs. Naming another one needs membership:assign on it.")
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	/** @description Optional JSON Schema (draft 2020-12, type object) of the manual-invoke payload. */
	// @DataMember
	// @ApiMember(Description="Optional JSON Schema (draft 2020-12, type object) of the manual-invoke payload.")
	Inputs map[string]interface{} `json:"inputs,omitempty"`
	/** @description Optional: the event that starts the workflow — { source: database | membership | files | payments | ai, event: e.g. database.record.inserted, schema: the collection (database only), condition: optional sandbox code that must return true }. Publishing writes the matching trigger; the trigger screens cannot change it. */
	// @DataMember
	// @ApiMember(Description="Optional: the event that starts the workflow — { source: database | membership | files | payments | ai, event: e.g. database.record.inserted, schema: the collection (database only), condition: optional sandbox code that must return true }. Publishing writes the matching trigger; the trigger screens cannot change it.")
	Trigger *WorkflowStartEventDto `json:"trigger,omitempty"`
	// @DataMember
	Start *string `json:"start,omitempty"`
	/** @description 1–200 steps. */
	// @DataMember
	// @ApiMember(Description="1–200 steps.", IsRequired=true)
	Steps []WorkflowStepDto `json:"steps"`
	// @DataMember
	OnError *WorkflowOnErrorDto `json:"onError,omitempty"`
	// @DataMember
	Limits *WorkflowLimitsDto `json:"limits,omitempty"`
}

type MarketplaceAccessLevel string

const (
	MarketplaceAccessLevelNone          MarketplaceAccessLevel = "None"
	MarketplaceAccessLevelViewer                               = "Viewer"
	MarketplaceAccessLevelFunctionsOnly                        = "FunctionsOnly"
	MarketplaceAccessLevelReadOnly                             = "ReadOnly"
	MarketplaceAccessLevelFullAccess                           = "FullAccess"
	MarketplaceAccessLevelManage                               = "Manage"
)

type SavePushTemplate struct {
	CodeMashRequestBase
	/** @description The template's display name. */
	// @ApiMember(Description="The template's display name.", IsRequired=true)
	TemplateName string `json:"templateName"`
	/** @description Optional free-text description of the template's purpose. */
	// @ApiMember(Description="Optional free-text description of the template's purpose.")
	Description *string `json:"description,omitempty"`
	/** @description Whether the template is Transactional or Marketing. */
	// @ApiMember(Description="Whether the template is Transactional or Marketing.")
	CommunicationChannel CommunicationChannel `json:"communicationChannel,omitempty"`
	/** @description Optional tags for organizing/filtering templates. */
	// @ApiMember(Description="Optional tags for organizing/filtering templates.")
	Tags []string `json:"tags,omitempty"`
	/** @description The per-locale translations (title/body/subtitle) that make up the template content. */
	// @ApiMember(Description="The per-locale translations (title/body/subtitle) that make up the template content.", IsRequired=true)
	Translations []PushMessageTranslationDto `json:"translations"`
}

type DeviceType string

const (
	DeviceTypeUnknown DeviceType = "Unknown"
	DeviceTypePhone              = "Phone"
	DeviceTypeTablet             = "Tablet"
	DeviceTypeDesktop            = "Desktop"
	DeviceTypeTv                 = "Tv"
)

// @DataContract
type PushDeviceDto struct {
	// @DataMember
	DeviceId *string `json:"deviceId,omitempty"`
	// @DataMember
	DeviceOs string `json:"deviceOs"`
	// @DataMember
	Token string `json:"token"`
	// @DataMember
	Brand *string `json:"brand,omitempty"`
	// @DataMember
	Manufacturer *string `json:"manufacturer,omitempty"`
	// @DataMember
	ModelName *string `json:"modelName,omitempty"`
	// @DataMember
	DeviceName *string `json:"deviceName,omitempty"`
	// @DataMember
	DeviceType *DeviceType `json:"deviceType,omitempty"`
	// @DataMember
	OsName *string `json:"osName,omitempty"`
	// @DataMember
	OsVersion *string `json:"osVersion,omitempty"`
	// @DataMember
	PlatformApiLevel *int `json:"platformApiLevel,omitempty"`
}

type EmbeddingProvider string

const (
	EmbeddingProviderVoyage EmbeddingProvider = "Voyage"
	EmbeddingProviderOpenAI                   = "OpenAI"
)

type EmbeddingIntegrationRequest struct {
	IntegrationId   *string           `json:"integrationId,omitempty"`
	Provider        EmbeddingProvider `json:"provider,omitempty"`
	IntegrationName string            `json:"integrationName"`
	IsEnabled       *bool             `json:"isEnabled,omitempty"`
	Endpoint        *string           `json:"endpoint,omitempty"`
	Model           string            `json:"model"`
	Dimension       int               `json:"dimension,omitempty"`
	ApiKey          string            `json:"apiKey"`
}

type ImportColumnMappingDto struct {
	// @DataMember
	CsvColumnIndex int `json:"csvColumnIndex,omitempty"`
	// @DataMember
	CsvHeader *string `json:"csvHeader,omitempty"`
	// @DataMember
	PropertyName *string `json:"propertyName,omitempty"`
	// @DataMember
	DontImportOnError bool `json:"dontImportOnError,omitempty"`
}

type CaseResolutionFixKind string

const (
	CaseResolutionFixKindCodeFix             CaseResolutionFixKind = "CodeFix"
	CaseResolutionFixKindConfigChange                              = "ConfigChange"
	CaseResolutionFixKindCustomerInstruction                       = "CustomerInstruction"
	CaseResolutionFixKindKnownLimitation                           = "KnownLimitation"
	CaseResolutionFixKindDuplicate                                 = "Duplicate"
)

// @DataContract
type CaseResolutionDto struct {
	// @DataMember
	Problem string `json:"problem"`
	// @DataMember
	Symptoms []string `json:"symptoms"`
	// @DataMember
	RootCause string `json:"rootCause"`
	// @DataMember
	Fix CaseResolutionFixKind `json:"fix,omitempty"`
	// @DataMember
	FixDetail *string `json:"fixDetail,omitempty"`
	// @DataMember
	AffectedVersions []string `json:"affectedVersions,omitempty"`
}

// @DataContract
type CodeMashRelease string

const (
	CodeMashReleaseNotSet         CodeMashRelease = "NotSet"
	CodeMashReleaseCommunity                      = "Community"
	CodeMashReleaseManagedService                 = "ManagedService"
	CodeMashReleaseEnterprise                     = "Enterprise"
)

type CodeMashRuntime string

const (
	CodeMashRuntimeDevelopment CodeMashRuntime = "Development"
	CodeMashRuntimeCI                          = "CI"
	CodeMashRuntimeStaging                     = "Staging"
	CodeMashRuntimeProduction                  = "Production"
)

type EchoRegionDto struct {
	Code        string `json:"code"`
	DisplayName string `json:"displayName"`
	ApiUrl      string `json:"apiUrl"`
	HubUrl      string `json:"hubUrl"`
}

type EchoAgentSnippetDto struct {
	Client      string `json:"client"`
	Kind        string `json:"kind"`
	Recommended bool   `json:"recommended,omitempty"`
	Auth        string `json:"auth"`
	Config      string `json:"config"`
}

type EchoAgentDto struct {
	McpUrl                 string                `json:"mcpUrl"`
	OAuthMetadataUrl       *string               `json:"oAuthMetadataUrl,omitempty"`
	InstallationType       string                `json:"installationType"`
	OnboardingDocsUrl      string                `json:"onboardingDocsUrl"`
	ToolsUrl               string                `json:"toolsUrl"`
	OpenApiUrl             *string               `json:"openApiUrl,omitempty"`
	CliPackage             string                `json:"cliPackage"`
	CliInstallCommand      string                `json:"cliInstallCommand"`
	DeviceAuthorizationUrl string                `json:"deviceAuthorizationUrl"`
	DeviceTokenUrl         string                `json:"deviceTokenUrl"`
	Snippets               []EchoAgentSnippetDto `json:"snippets"`
}

type EchoHostingPlatformDto struct {
	Provider string `json:"provider"`
	IsAws    bool   `json:"isAws,omitempty"`
}

type EchoConnectDto struct {
	Providers []QuickConnectProviderDto `json:"providers"`
}

type EchoKeylessDto struct {
	Issuer            string  `json:"issuer"`
	Available         bool    `json:"available,omitempty"`
	UnavailableReason *string `json:"unavailableReason,omitempty"`
}

type PublicBrandDto struct {
	DisplayName string  `json:"displayName"`
	MainColor   *string `json:"mainColor,omitempty"`
	AccentColor *string `json:"accentColor,omitempty"`
	LogoUrl     *string `json:"logoUrl,omitempty"`
	IconUrl     *string `json:"iconUrl,omitempty"`
}

type PublicSocialSignInDto struct {
	Provider    string  `json:"provider"`
	DisplayName string  `json:"displayName"`
	StartPath   string  `json:"startPath"`
	StartUrl    *string `json:"startUrl,omitempty"`
	CallbackUrl *string `json:"callbackUrl,omitempty"`
}

type PublicPasswordPolicyDto struct {
	MinLength      int     `json:"minLength,omitempty"`
	MaxLength      *int    `json:"maxLength,omitempty"`
	MinNumbers     *int    `json:"minNumbers,omitempty"`
	MinUpper       *int    `json:"minUpper,omitempty"`
	MinLower       *int    `json:"minLower,omitempty"`
	MinSpecial     *int    `json:"minSpecial,omitempty"`
	AllowedSpecial *string `json:"allowedSpecial,omitempty"`
}

type PublicAuthDto struct {
	SocialProviders []string                 `json:"socialProviders"`
	SocialSignIn    []PublicSocialSignInDto  `json:"socialSignIn"`
	Passkey         bool                     `json:"passkey,omitempty"`
	Methods         []string                 `json:"methods,omitempty"`
	PasswordPolicy  *PublicPasswordPolicyDto `json:"passwordPolicy,omitempty"`
}

type PublicAiAssistantDto struct {
	Id      string  `json:"id"`
	Name    string  `json:"name"`
	Welcome *string `json:"welcome,omitempty"`
}

type PublicAiChatDto struct {
	Enabled    bool                   `json:"enabled,omitempty"`
	Assistants []PublicAiAssistantDto `json:"assistants"`
}

// @DataContract
type ExecutionIdentityRefusalDto struct {
	// @DataMember
	ErrorCode string `json:"errorCode"`
	// @DataMember
	Message string `json:"message"`
}

// @DataContract
type TriggerAttentionDto struct {
	// @DataMember
	TriggerId string `json:"triggerId"`
	// @DataMember
	TriggerType TriggerType `json:"triggerType,omitempty"`
	// @DataMember
	Reason string `json:"reason"`
	// @DataMember
	AtUtc time.Time `json:"atUtc,omitempty"`
}

type PaginatedResponse[TViewModelProjection any] struct {
	Items         IList[TViewModelProjection] `json:"items"`
	HasMore       bool                        `json:"hasMore,omitempty"`
	HasPrevious   bool                        `json:"hasPrevious,omitempty"`
	StartingAfter *string                     `json:"startingAfter,omitempty"`
	EndingBefore  *string                     `json:"endingBefore,omitempty"`
}

// @DataContract
type WorkflowRunActorDto struct {
	// @DataMember
	UserId *string `json:"userId,omitempty"`
	// @DataMember
	Kind string `json:"kind"`
}

// @DataContract
type WorkflowRunErrorDto struct {
	// @DataMember
	Code *string `json:"code,omitempty"`
	// @DataMember
	StepId *string `json:"stepId,omitempty"`
	// @DataMember
	Reason *string `json:"reason,omitempty"`
	// @DataMember
	Message *string `json:"message,omitempty"`
}

// @DataContract
type TriggerRunProducedDto struct {
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	Id *string `json:"id,omitempty"`
}

// @DataContract
type TriggerRunListProjection struct {
	// @DataMember
	RunId string `json:"runId"`
	// @DataMember
	TriggerId string `json:"triggerId"`
	// @DataMember
	TriggerType TriggerType `json:"triggerType,omitempty"`
	// @DataMember
	TriggerName *string `json:"triggerName,omitempty"`
	// @DataMember
	Event string `json:"event"`
	// @DataMember
	Action *string `json:"action,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	StartedAt time.Time `json:"startedAt,omitempty"`
	// @DataMember
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	// @DataMember
	DurationMs *int64 `json:"durationMs,omitempty"`
	// @DataMember
	StartedBy *WorkflowRunActorDto `json:"startedBy,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ExecutionIdentityName *string `json:"executionIdentityName,omitempty"`
	// @DataMember
	ExecutionIdentityIsDefault bool `json:"executionIdentityIsDefault,omitempty"`
	// @DataMember
	Error *WorkflowRunErrorDto `json:"error,omitempty"`
	// @DataMember
	Produced *TriggerRunProducedDto `json:"produced,omitempty"`
}

// @DataContract
type TriggerRunDto struct {
	TriggerRunListProjection
	// @DataMember
	SchemaId *string `json:"schemaId,omitempty"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	CorrelationId *string `json:"correlationId,omitempty"`
	// @DataMember
	Queue *string `json:"queue,omitempty"`
	// @DataMember
	MessageId *string `json:"messageId,omitempty"`
	// @DataMember
	MissingPermissions *string `json:"missingPermissions,omitempty"`
	// @DataMember
	Deliveries *int `json:"deliveries,omitempty"`
	// @DataMember
	RecordCount *int `json:"recordCount,omitempty"`
}

type TriggerActivationTestProblem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
}

// @DataContract
type FlexClusterDatabaseDto struct {
	// @DataMember
	ProjectId string `json:"projectId"`
	// @DataMember
	ProjectName string `json:"projectName"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	IntegrationId string `json:"integrationId"`
	// @DataMember
	IntegrationName string `json:"integrationName"`
	// @DataMember
	DatabaseName *string `json:"databaseName,omitempty"`
}

// @DataContract
type FlexClusterUsageDto struct {
	// @DataMember
	DatabaseCount int `json:"databaseCount,omitempty"`
	// @DataMember
	StorageBytes *int64 `json:"storageBytes,omitempty"`
	// @DataMember
	Connections *int `json:"connections,omitempty"`
	// @DataMember
	OperationsPerSecond *float64 `json:"operationsPerSecond,omitempty"`
}

// @DataContract
type FlexClusterDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	AtlasClusterName string `json:"atlasClusterName"`
	// @DataMember
	NorbixRegionCode string `json:"norbixRegionCode"`
	// @DataMember
	TierCode string `json:"tierCode"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	Databases []FlexClusterDatabaseDto `json:"databases"`
	// @DataMember
	Usage FlexClusterUsageDto `json:"usage"`
	// @DataMember
	NearLimits []string `json:"nearLimits"`
	// @DataMember
	NextTierCode *string `json:"nextTierCode,omitempty"`
	// @DataMember
	TopTierCode string `json:"topTierCode"`
}

// @DataContract
type AccountOwnerDto struct {
	// @DataMember
	Email string `json:"email"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	BillingEmail *string `json:"billingEmail,omitempty"`
	// @DataMember
	OperationsEmail *string `json:"operationsEmail,omitempty"`
	// @DataMember
	SecurityEmail *string `json:"securityEmail,omitempty"`
}

// @Flags()
type AccountStatus int

const (
	AccountStatusRegistered        AccountStatus = 1
	AccountStatusPendingValidation AccountStatus = 2
	AccountStatusActive            AccountStatus = 8
	AccountStatusInActive          AccountStatus = 16
	AccountStatusBlocked           AccountStatus = 32
	AccountStatusUnregistered      AccountStatus = 64
)

// @DataContract
type BundleDiscountDto struct {
	// @DataMember
	Code *string `json:"code,omitempty"`
	// @DataMember
	PercentOff *float64 `json:"percentOff,omitempty"`
	// @DataMember
	AmountOff *int64 `json:"amountOff,omitempty"`
	// @DataMember
	Currency *string `json:"currency,omitempty"`
	// @DataMember
	Months *int `json:"months,omitempty"`
	// @DataMember
	EndsAt *time.Time `json:"endsAt,omitempty"`
}

// @DataContract
type AccountStatusDto struct {
	// @DataMember
	AccountId string `json:"accountId"`
	// @DataMember
	AccountIdAsGuid string `json:"accountIdAsGuid,omitempty"`
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	LoggedInUserId string `json:"loggedInUserId"`
	// @DataMember
	LoggedInUserEmail *string `json:"loggedInUserEmail,omitempty"`
	// @DataMember
	Status AccountStatus `json:"status,omitempty"`
	// @DataMember
	ProjectCap int `json:"projectCap,omitempty"`
	// @DataMember
	Permissions []string `json:"permissions"`
	// @DataMember
	Roles []string `json:"roles"`
	// @DataMember
	AllowedProjects []string `json:"allowedProjects,omitempty"`
	// @DataMember
	TrialWasIssued bool `json:"trialWasIssued,omitempty"`
	// @DataMember
	Bundle *ManagedServiceBundle `json:"bundle,omitempty"`
	// @DataMember
	BillingPeriod *SubscriptionBillingPeriod `json:"billingPeriod,omitempty"`
	// @DataMember
	IsTrial bool `json:"isTrial,omitempty"`
	// @DataMember
	ExtraRegions int `json:"extraRegions,omitempty"`
	// @DataMember
	Discount *BundleDiscountDto `json:"discount,omitempty"`
	// @DataMember
	RenewsOn *time.Time `json:"renewsOn,omitempty"`
	// @DataMember
	EnabledProjects int `json:"enabledProjects,omitempty"`
	// @DataMember
	EmailVerified bool `json:"emailVerified,omitempty"`
	// @DataMember
	JoinedByInvitation bool `json:"joinedByInvitation,omitempty"`
}

// @DataContract
type BundlePriceDto struct {
	// @DataMember
	Amount int64 `json:"amount,omitempty"`
	// @DataMember
	Currency string `json:"currency"`
}

// @DataContract
type ExtraRegionPriceDto struct {
	// @DataMember
	Monthly BundlePriceDto `json:"monthly"`
	// @DataMember
	Annual BundlePriceDto `json:"annual"`
}

// @DataContract
type ManagedServiceBundleDto struct {
	// @DataMember
	Bundle ManagedServiceBundle `json:"bundle,omitempty"`
	// @DataMember
	ProjectCap int `json:"projectCap,omitempty"`
	// @DataMember
	Monthly BundlePriceDto `json:"monthly"`
	// @DataMember
	Annual BundlePriceDto `json:"annual"`
	// @DataMember
	RegionCap *int `json:"regionCap,omitempty"`
	// @DataMember
	ExtraRegion *ExtraRegionPriceDto `json:"extraRegion,omitempty"`
}

// @DataContract
type UsageBillingClusterChargeDto struct {
	// @DataMember
	AtlasProjectId string `json:"atlasProjectId"`
	// @DataMember
	AtlasClusterName string `json:"atlasClusterName"`
	// @DataMember
	Cents int64 `json:"cents,omitempty"`
}

// @DataContract
type UsageBillingPeriodDto struct {
	// @DataMember
	Period string `json:"period"`
	// @DataMember
	TotalCents int64 `json:"totalCents,omitempty"`
	// @DataMember
	PerCluster []UsageBillingClusterChargeDto `json:"perCluster"`
	// @DataMember
	RecordedAtUtc time.Time `json:"recordedAtUtc,omitempty"`
	// @DataMember
	Waived *string `json:"waived,omitempty"`
}

// @DataContract
type UsageBillingIngestionFailureDto struct {
	// @DataMember
	Reason string `json:"reason"`
	// @DataMember
	Period *string `json:"period,omitempty"`
	// @DataMember
	StripeEventId string `json:"stripeEventId"`
	// @DataMember
	Message string `json:"message"`
	// @DataMember
	ReportedAtUtc time.Time `json:"reportedAtUtc,omitempty"`
}

// @DataContract
type UsageWorkflowProjectDto struct {
	// @DataMember
	ProjectId string `json:"projectId"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	Runs int64 `json:"runs,omitempty"`
	// @DataMember
	StepRuns int64 `json:"stepRuns,omitempty"`
}

// @DataContract
type UsageWorkflowPeriodDto struct {
	// @DataMember
	Period string `json:"period"`
	// @DataMember
	Runs int64 `json:"runs,omitempty"`
	// @DataMember
	StepRuns int64 `json:"stepRuns,omitempty"`
	// @DataMember
	PerProject []UsageWorkflowProjectDto `json:"perProject"`
}

// @DataContract
type UsageBillingDto struct {
	// @DataMember
	AccountId string `json:"accountId"`
	// @DataMember
	Atlas map[string]UsageBillingPeriodDto `json:"atlas"`
	// @DataMember
	IngestionFailures []UsageBillingIngestionFailureDto `json:"ingestionFailures"`
	// @DataMember
	Workflows map[string]UsageWorkflowPeriodDto `json:"workflows"`
}

// @DataContract
type CostsRegionRefDto struct {
	// @DataMember
	Code string `json:"code"`
	// @DataMember
	Name string `json:"name"`
}

// @DataContract
type CostsPlanDto struct {
	// @DataMember
	Bundle *ManagedServiceBundle `json:"bundle,omitempty"`
	// @DataMember
	BillingPeriod *SubscriptionBillingPeriod `json:"billingPeriod,omitempty"`
	// @DataMember
	IsTrial bool `json:"isTrial,omitempty"`
	// @DataMember
	RenewsOn *time.Time `json:"renewsOn,omitempty"`
	// @DataMember
	EnabledProjects int `json:"enabledProjects,omitempty"`
	// @DataMember
	ProjectCap int `json:"projectCap,omitempty"`
	// @DataMember
	IncludedRegions *int `json:"includedRegions,omitempty"`
	// @DataMember
	Regions []CostsRegionRefDto `json:"regions"`
}

// @DataContract
type CostsChargeDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	ClusterId *string `json:"clusterId,omitempty"`
	// @DataMember
	Cents int64 `json:"cents,omitempty"`
}

// @DataContract
type CostsExtraUsageDto struct {
	// @DataMember
	TotalCents int64 `json:"totalCents,omitempty"`
	// @DataMember
	Waived *string `json:"waived,omitempty"`
	// @DataMember
	Lines []CostsChargeDto `json:"lines"`
}

// @DataContract
type CostsDatabaseDto struct {
	// @DataMember
	ProjectId string `json:"projectId"`
	// @DataMember
	ProjectName string `json:"projectName"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	IntegrationName string `json:"integrationName"`
}

// @DataContract
type CostsClusterDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	Region CostsRegionRefDto `json:"region"`
	// @DataMember
	TierCode string `json:"tierCode"`
	// @DataMember
	DatabaseCount int `json:"databaseCount,omitempty"`
	// @DataMember
	ThisMonthCents *int64 `json:"thisMonthCents,omitempty"`
	// @DataMember
	Databases []CostsDatabaseDto `json:"databases"`
}

// @DataContract
type CostsAddOnDto struct {
	// @DataMember
	Code string `json:"code"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Quantity int `json:"quantity,omitempty"`
}

// @DataContract
type CostsRegionDto struct {
	// @DataMember
	Region CostsRegionRefDto `json:"region"`
	// @DataMember
	ProjectCount int `json:"projectCount,omitempty"`
	// @DataMember
	Clusters []CostsClusterDto `json:"clusters"`
}

// @DataContract
type CurrentMonthCostsDto struct {
	// @DataMember
	Period string `json:"period"`
	// @DataMember
	Plan CostsPlanDto `json:"plan"`
	// @DataMember
	ExtraUsage *CostsExtraUsageDto `json:"extraUsage,omitempty"`
	// @DataMember
	Clusters []CostsClusterDto `json:"clusters"`
	// @DataMember
	AddOns []CostsAddOnDto `json:"addOns"`
	// @DataMember
	OtherRegions []CostsRegionDto `json:"otherRegions"`
}

// @DataContract
type PromotionSummaryDto struct {
	// @DataMember
	Added int `json:"added,omitempty"`
	// @DataMember
	Changed int `json:"changed,omitempty"`
	// @DataMember
	Unchanged int `json:"unchanged,omitempty"`
	// @DataMember
	Deleted int `json:"deleted,omitempty"`
	// @DataMember
	Kept int `json:"kept,omitempty"`
	// @DataMember
	Skipped int `json:"skipped,omitempty"`
	// @DataMember
	RecordsAtRisk int64 `json:"recordsAtRisk,omitempty"`
	// @DataMember
	IntegrationsSeeded int `json:"integrationsSeeded,omitempty"`
	// @DataMember
	IntegrationsSkipped int `json:"integrationsSkipped,omitempty"`
	// @DataMember
	IntegrationsMapped int `json:"integrationsMapped,omitempty"`
	// @DataMember
	IntegrationsRemoved int `json:"integrationsRemoved,omitempty"`
	// @DataMember
	IsNoOp bool `json:"isNoOp,omitempty"`
}

// @DataContract
type PromotionItemChangeDto struct {
	// @DataMember
	Type string `json:"type"`
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name *string `json:"name,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	MatchedBy *string `json:"matchedBy,omitempty"`
	// @DataMember
	PreviousTargetId *string `json:"previousTargetId,omitempty"`
	// @DataMember
	BuiltIn bool `json:"builtIn,omitempty"`
	// @DataMember
	RecordCount *int64 `json:"recordCount,omitempty"`
	// @DataMember
	Note *string `json:"note,omitempty"`
}

// @DataContract
type PromotionIntegrationTargetDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Provider string `json:"provider"`
	// @DataMember
	IsDefault bool `json:"isDefault,omitempty"`
}

// @DataContract
type PromotionIntegrationChangeDto struct {
	// @DataMember
	Module string `json:"module"`
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Provider string `json:"provider"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	DefaultAction string `json:"defaultAction"`
	// @DataMember
	Action *string `json:"action,omitempty"`
	// @DataMember
	TargetId *string `json:"targetId,omitempty"`
	// @DataMember
	MapToId *string `json:"mapToId,omitempty"`
	// @DataMember
	HoldsSecret bool `json:"holdsSecret,omitempty"`
	// @DataMember
	IsFake bool `json:"isFake,omitempty"`
	// @DataMember
	RealSender bool `json:"realSender,omitempty"`
	// @DataMember
	Targets []PromotionIntegrationTargetDto `json:"targets"`
	// @DataMember
	Warning *string `json:"warning,omitempty"`
	// @DataMember
	Note *string `json:"note,omitempty"`
}

// @DataContract
type PromotionNotPromotedDto struct {
	// @DataMember
	Area string `json:"area"`
	// @DataMember
	Scope string `json:"scope"`
	// @DataMember
	Reason string `json:"reason"`
	// @DataMember
	Count *int `json:"count,omitempty"`
}

// @DataContract
type PromotionItemDto struct {
	// @DataMember
	Type string `json:"type"`
	// @DataMember
	Id string `json:"id"`
}

// @DataContract
type PromotionBlockerDto struct {
	// @DataMember
	ContentType string `json:"contentType"`
	// @DataMember
	ContentId string `json:"contentId"`
	// @DataMember
	RefKind string `json:"refKind"`
	// @DataMember
	UnresolvedRef string `json:"unresolvedRef"`
}

// @DataContract
type PromotionTermChangeDto struct {
	// @DataMember
	TaxonomyId string `json:"taxonomyId"`
	// @DataMember
	TermId string `json:"termId"`
	// @DataMember
	Slug *string `json:"slug,omitempty"`
	// @DataMember
	Change string `json:"change"`
}

// @DataContract
type PromotionResultDto struct {
	// @DataMember
	Summary PromotionSummaryDto `json:"summary"`
	// @DataMember
	Items []PromotionItemChangeDto `json:"items"`
	// @DataMember
	Integrations []PromotionIntegrationChangeDto `json:"integrations"`
	// @DataMember
	NotPromoted []PromotionNotPromotedDto `json:"notPromoted"`
	// @DataMember
	RequiresConfirmation bool `json:"requiresConfirmation,omitempty"`
	// @DataMember
	ContentMirrored []PromotionItemDto `json:"contentMirrored"`
	// @DataMember
	ContentDeleted []PromotionItemDto `json:"contentDeleted"`
	// @DataMember
	IntegrationsSeeded []PromotionItemDto `json:"integrationsSeeded"`
	// @DataMember
	IntegrationsToProvision []PromotionItemDto `json:"integrationsToProvision"`
	// @DataMember
	IntegrationsSkipped []PromotionItemDto `json:"integrationsSkipped"`
	// @DataMember
	Blockers []PromotionBlockerDto `json:"blockers"`
	// @DataMember
	TermChanges []PromotionTermChangeDto `json:"termChanges"`
	// @DataMember
	Warnings []PromotionBlockerDto `json:"warnings"`
	// @DataMember
	FromVersion *int64 `json:"fromVersion,omitempty"`
	// @DataMember
	WasDryRun bool `json:"wasDryRun,omitempty"`
	// @DataMember
	Promoted *bool `json:"promoted,omitempty"`
	// @DataMember
	Message *string `json:"message,omitempty"`
}

// @DataContract
type BuiltInRepairDto struct {
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	Items []PromotionItemChangeDto `json:"items"`
	// @DataMember
	IsNoOp bool `json:"isNoOp,omitempty"`
}

// @DataContract
type EnvironmentAdminUrlDto struct {
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	AdminUrl *string `json:"adminUrl,omitempty"`
	// @DataMember
	EffectiveAdminUrl *string `json:"effectiveAdminUrl,omitempty"`
	// @DataMember
	Source string `json:"source"`
	// @DataMember
	Note *string `json:"note,omitempty"`
}

// @DataContract
type ProjectEnvironmentsDto struct {
	// @DataMember
	Environments []string `json:"environments"`
	// @DataMember
	PromotionOrder []string `json:"promotionOrder"`
	// @DataMember
	AdminUrls []EnvironmentAdminUrlDto `json:"adminUrls"`
}

type ProjectStatus string

const (
	ProjectStatusActive             ProjectStatus = "Active"
	ProjectStatusProvisioning                     = "Provisioning"
	ProjectStatusProvisioningFailed               = "ProvisioningFailed"
	ProjectStatusNoDatabase                       = "NoDatabase"
	ProjectStatusDisabled                         = "Disabled"
	ProjectStatusSuspended                        = "Suspended"
	ProjectStatusRemoved                          = "Removed"
)

type Continent string

const (
	ContinentAfrica       Continent = "Africa"
	ContinentAntarctica             = "Antarctica"
	ContinentAsia                   = "Asia"
	ContinentEurope                 = "Europe"
	ContinentNorthAmerica           = "NorthAmerica"
	ContinentOceania                = "Oceania"
	ContinentSouthAmerica           = "SouthAmerica"
)

type ProjectRegionDto struct {
	Id        string     `json:"id"`
	Continent *Continent `json:"continent,omitempty"`
	Name      *string    `json:"name,omitempty"`
}

// @DataContract
type ProjectBrandDto struct {
	// @DataMember
	MainColor *string `json:"mainColor,omitempty"`
	// @DataMember
	AccentColor *string `json:"accentColor,omitempty"`
	// @DataMember
	Logo *FileResourceRefDto `json:"logo,omitempty"`
	// @DataMember
	Icon *FileResourceRefDto `json:"icon,omitempty"`
	// @DataMember
	LogoEnv *string `json:"logoEnv,omitempty"`
	// @DataMember
	IconEnv *string `json:"iconEnv,omitempty"`
}

type NotificationsSettingsGroupDto struct {
	Tag  string   `json:"tag"`
	Tags []string `json:"tags"`
}

type NotificationSettingsChannelDto struct {
	Channel CommunicationChannel            `json:"channel,omitempty"`
	Groups  []NotificationsSettingsGroupDto `json:"groups"`
}

type NotificationSettingsDto struct {
	Channels  []NotificationSettingsChannelDto `json:"channels"`
	AllGroups []GroupDefinitionDto             `json:"allGroups"`
	AllTags   []TagDefinitionDto               `json:"allTags"`
}

// @DataContract
type ProjectEnvironmentAdminUrlDto struct {
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	Url string `json:"url"`
}

// @DataContract
type ProjectEnvironmentExecutionIdentityDto struct {
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	UserId string `json:"userId"`
}

// @DataContract
type AuthenticationFlowPasswordPolicyDto struct {
	// @DataMember
	MinLength int `json:"minLength,omitempty"`
	// @DataMember
	MaxLength *int `json:"maxLength,omitempty"`
	// @DataMember
	MinNumbers *int `json:"minNumbers,omitempty"`
	// @DataMember
	MinUpper *int `json:"minUpper,omitempty"`
	// @DataMember
	MinLower *int `json:"minLower,omitempty"`
	// @DataMember
	MinSpecial *int `json:"minSpecial,omitempty"`
	// @DataMember
	AllowedSpecial *string `json:"allowedSpecial,omitempty"`
}

// @DataContract
type AuthenticationFlowSummaryDto struct {
	// @DataMember
	Type string `json:"type"`
	// @DataMember
	Provider *string `json:"provider,omitempty"`
	// @DataMember
	PasswordComplexity *AuthenticationFlowPasswordPolicyDto `json:"passwordComplexity,omitempty"`
	// @DataMember
	RequireEmailVerification *bool `json:"requireEmailVerification,omitempty"`
}

// @DataContract
type AiAssistantDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	WelcomeMessage *string `json:"welcomeMessage,omitempty"`
	// @DataMember
	SystemPrompt *string `json:"systemPrompt,omitempty"`
	// @DataMember
	Toolsets []string `json:"toolsets"`
	// @DataMember
	LlmIntegrationId *string `json:"llmIntegrationId,omitempty"`
	// @DataMember
	Model *string `json:"model,omitempty"`
	// @DataMember
	MemoryEnabled bool `json:"memoryEnabled,omitempty"`
	// @DataMember
	RagSourceIds []string `json:"ragSourceIds"`
	// @DataMember
	WeakMatchThreshold *float64 `json:"weakMatchThreshold,omitempty"`
	// @DataMember
	PlanId *string `json:"planId,omitempty"`
	// @DataMember
	IsDefault bool `json:"isDefault,omitempty"`
}

// @DataContract
type ProjectAiSettingsDto struct {
	// @DataMember
	Enabled bool `json:"enabled,omitempty"`
	// @DataMember
	DefaultLlmIntegrationId *string `json:"defaultLlmIntegrationId,omitempty"`
	// @DataMember
	DefaultModel *string `json:"defaultModel,omitempty"`
	// @DataMember
	Assistants []AiAssistantDto `json:"assistants"`
	// @DataMember
	EmbedFiles bool `json:"embedFiles,omitempty"`
	// @DataMember
	Plans []AiPlanDto `json:"plans"`
	// @DataMember
	PlanRoleAssignments []AiPlanRoleAssignmentDto `json:"planRoleAssignments"`
	// @DataMember
	DefaultPlanId *string `json:"defaultPlanId,omitempty"`
}

// @DataContract
type TriggerDto struct {
	// @DataMember
	Type TriggerType `json:"type,omitempty"`
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	ThenAction interface{} `json:"thenAction"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	ActivationCode *string `json:"activationCode,omitempty"`
	// @DataMember
	SavedByAuthId *string `json:"savedByAuthId,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ExecutionIdentity *ExecutionIdentitySummaryDto `json:"executionIdentity,omitempty"`
	// @DataMember
	ManagedByWorkflowId *string `json:"managedByWorkflowId,omitempty"`
}

// @DataContract
type SchemaTriggerDto struct {
	TriggerDto
	// @DataMember
	SchemaId string `json:"schemaId"`
	// @DataMember
	When SchemaTriggerType `json:"when,omitempty"`
	// @DataMember
	ConfigurationCode *string `json:"configurationCode,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
}

// @DataContract
type DatabaseDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	Triggers []SchemaTriggerDto `json:"triggers,omitempty"`
	// @DataMember
	DefaultIntegrationViewIds map[string]string `json:"defaultIntegrationViewIds"`
}

// @DataContract
type EmailDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	DefaultIntegrationViewIds map[string]string `json:"defaultIntegrationViewIds"`
}

// @DataContract
type AiDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	DefaultIntegrationViewIds map[string]string `json:"defaultIntegrationViewIds"`
	// @DataMember
	DefaultIntegrationViewId *string `json:"defaultIntegrationViewId,omitempty"`
}

// @DataContract
type MembershipTriggerDto struct {
	TriggerDto
	// @DataMember
	When MembershipTriggerType `json:"when,omitempty"`
}

type RoleItemDto struct {
	Id               string   `json:"id"`
	Name             string   `json:"name"`
	DisplayName      *string  `json:"displayName,omitempty"`
	Description      *string  `json:"description,omitempty"`
	IsSystem         bool     `json:"isSystem,omitempty"`
	AttachedPolicies []string `json:"attachedPolicies,omitempty"`
}

type PermissionEffect string

const (
	PermissionEffectAllow PermissionEffect = "Allow"
	PermissionEffectDeny                   = "Deny"
)

type PermissionDto struct {
	Sid       *string          `json:"sid,omitempty"`
	Effect    PermissionEffect `json:"effect,omitempty"`
	Actions   []string         `json:"actions"`
	Resources []string         `json:"resources"`
}

type PolicyItemDto struct {
	Id          string          `json:"id"`
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	IsSystem    bool            `json:"isSystem,omitempty"`
	Version     string          `json:"version"`
	Permissions []PermissionDto `json:"permissions,omitempty"`
}

// @DataContract
type AuthorizationDto struct {
	// @DataMember
	UserRegistersAsRole *string `json:"userRegistersAsRole,omitempty"`
	// @DataMember
	AllowedRegisterRoles []string `json:"allowedRegisterRoles,omitempty"`
	// @DataMember
	AllowedProviderRegisterRoles []string `json:"allowedProviderRegisterRoles,omitempty"`
}

// @DataContract
type MembershipDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	Triggers []MembershipTriggerDto `json:"triggers,omitempty"`
	// @DataMember
	CustomRoles []RoleItemDto `json:"customRoles,omitempty"`
	// @DataMember
	CustomPolicies []PolicyItemDto `json:"customPolicies,omitempty"`
	// @DataMember
	SystemRoleAttachments []RoleItemDto `json:"systemRoleAttachments,omitempty"`
	// @DataMember
	SystemRoleAttachmentsRevisions map[string]int64 `json:"systemRoleAttachmentsRevisions,omitempty"`
	// @DataMember
	Authorization *AuthorizationDto `json:"authorization,omitempty"`
	// @DataMember
	RequireEmailValidation bool `json:"requireEmailValidation,omitempty"`
}

// @DataContract
type LogSettingsDto struct {
	// @DataMember
	SkipCloudDashboardLogs bool `json:"skipCloudDashboardLogs,omitempty"`
	// @DataMember
	SkipHttpBodyMeta bool `json:"skipHttpBodyMeta,omitempty"`
	// @DataMember
	AiChatLoggingEnabled bool `json:"aiChatLoggingEnabled,omitempty"`
}

// @DataContract
type LoggingDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	IsEstablished bool `json:"isEstablished,omitempty"`
	// @DataMember
	Settings *LogSettingsDto `json:"settings,omitempty"`
}

// @DataContract
type ServerEventsDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
}

// @DataContract
type PushDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	DefaultIntegrationViewIds map[string]string `json:"defaultIntegrationViewIds"`
	// @DataMember
	MarketingTags []TagDefinitionDto `json:"marketingTags,omitempty"`
	// @DataMember
	TransactionalTags []TagDefinitionDto `json:"transactionalTags,omitempty"`
}

// @DataContract
type SchedulerDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
}

// @DataContract
type CodeDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	WorkflowsEnabled bool `json:"workflowsEnabled,omitempty"`
}

// @DataContract
type FilesTriggerDto struct {
	TriggerDto
	// @DataMember
	When FilesTriggerType `json:"when,omitempty"`
	// @DataMember
	Folder *string `json:"folder,omitempty"`
}

// @DataContract
type FilesDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	Triggers []FilesTriggerDto `json:"triggers,omitempty"`
	// @DataMember
	DefaultIntegrationViewIds map[string]string `json:"defaultIntegrationViewIds"`
}

// @DataContract
type PaymentTriggerDto struct {
	TriggerDto
	// @DataMember
	When PaymentTriggerType `json:"when,omitempty"`
	// @DataMember
	Integrations []string `json:"integrations,omitempty"`
	// @DataMember
	Events []string `json:"events,omitempty"`
}

// @DataContract
type PaymentsDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	Triggers []PaymentTriggerDto `json:"triggers,omitempty"`
}

// @DataContract
type SmsDto struct {
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	DefaultIntegrationViewIds map[string]string `json:"defaultIntegrationViewIds"`
}

// @DataContract
type ProjectDto struct {
	// @DataMember
	AccountViewId string `json:"accountViewId"`
	// @DataMember
	ProjectStatus ProjectStatus `json:"projectStatus,omitempty"`
	// @DataMember
	IsActive bool `json:"isActive,omitempty"`
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	UniqueName string `json:"uniqueName"`
	// @DataMember
	HostLabel *string `json:"hostLabel,omitempty"`
	// @DataMember
	ApiHost *string `json:"apiHost,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	MarketingUrl *string `json:"marketingUrl,omitempty"`
	// @DataMember
	AdminUrl *string `json:"adminUrl,omitempty"`
	// @DataMember
	EffectiveAdminUrl *string `json:"effectiveAdminUrl,omitempty"`
	// @DataMember
	DefaultLanguage string `json:"defaultLanguage"`
	// @DataMember
	Languages []string `json:"languages"`
	// @DataMember
	PrimaryRegion *ProjectRegionDto `json:"primaryRegion,omitempty"`
	// @DataMember
	AdditionalRegions []ProjectRegionDto `json:"additionalRegions,omitempty"`
	// @DataMember
	IsMultiRegionEligible bool `json:"isMultiRegionEligible,omitempty"`
	// @DataMember
	Brand *ProjectBrandDto `json:"brand,omitempty"`
	// @DataMember
	NotificationSettings *NotificationSettingsDto `json:"notificationSettings,omitempty"`
	// @DataMember
	AllowedOrigins []string `json:"allowedOrigins,omitempty"`
	// @DataMember
	EmailClickTracking bool `json:"emailClickTracking,omitempty"`
	// @DataMember
	EnvironmentAdminUrls []ProjectEnvironmentAdminUrlDto `json:"environmentAdminUrls,omitempty"`
	// @DataMember
	DefaultExecutionIdentities []ProjectEnvironmentExecutionIdentityDto `json:"defaultExecutionIdentities,omitempty"`
	// @DataMember
	AdminPortalServiceUserId *string `json:"adminPortalServiceUserId,omitempty"`
	// @DataMember
	MembershipAuthenticationFlows []AuthenticationFlowSummaryDto `json:"membershipAuthenticationFlows,omitempty"`
	// @DataMember
	AiChat *ProjectAiSettingsDto `json:"aiChat,omitempty"`
	// @DataMember
	LegalTermsMarkdown *string `json:"legalTermsMarkdown,omitempty"`
	// @DataMember
	LegalPrivacyMarkdown *string `json:"legalPrivacyMarkdown,omitempty"`
	// @DataMember
	Environments []string `json:"environments"`
	// @DataMember
	EnvironmentRanks map[string]int `json:"environmentRanks"`
	// @DataMember
	Database *DatabaseDto `json:"database,omitempty"`
	// @DataMember
	Email *EmailDto `json:"email,omitempty"`
	// @DataMember
	Ai *AiDto `json:"ai,omitempty"`
	// @DataMember
	Membership *MembershipDto `json:"membership,omitempty"`
	// @DataMember
	Logging *LoggingDto `json:"logging,omitempty"`
	// @DataMember
	ServerEvents *ServerEventsDto `json:"serverEvents,omitempty"`
	// @DataMember
	Push *PushDto `json:"push,omitempty"`
	// @DataMember
	Scheduler *SchedulerDto `json:"scheduler,omitempty"`
	// @DataMember
	Code *CodeDto `json:"code,omitempty"`
	// @DataMember
	Files *FilesDto `json:"files,omitempty"`
	// @DataMember
	Payments *PaymentsDto `json:"payments,omitempty"`
	// @DataMember
	Sms *SmsDto `json:"sms,omitempty"`
	// @DataMember
	DatabaseEnabled bool `json:"databaseEnabled,omitempty"`
	// @DataMember
	EmailEnabled bool `json:"emailEnabled,omitempty"`
	// @DataMember
	MembershipEnabled bool `json:"membershipEnabled,omitempty"`
	// @DataMember
	LoggingEnabled bool `json:"loggingEnabled,omitempty"`
	// @DataMember
	ServerEventsEnabled bool `json:"serverEventsEnabled,omitempty"`
	// @DataMember
	PushEnabled bool `json:"pushEnabled,omitempty"`
	// @DataMember
	SchedulerEnabled bool `json:"schedulerEnabled,omitempty"`
	// @DataMember
	CodeEnabled bool `json:"codeEnabled,omitempty"`
	// @DataMember
	FilesEnabled bool `json:"filesEnabled,omitempty"`
	// @DataMember
	PaymentsEnabled bool `json:"paymentsEnabled,omitempty"`
	// @DataMember
	SmsEnabled bool `json:"smsEnabled,omitempty"`
	// @DataMember
	DefaultLlmIntegrationViewId *string `json:"defaultLlmIntegrationViewId,omitempty"`
	// @DataMember
	Connections int `json:"connections,omitempty"`
}

// @DataContract
type ProjectListItemDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	IsActive bool `json:"isActive,omitempty"`
	// @DataMember
	ProjectStatus ProjectStatus `json:"projectStatus,omitempty"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	UniqueName string `json:"uniqueName"`
	// @DataMember
	PrimaryRegion *ProjectRegionDto `json:"primaryRegion,omitempty"`
	// @DataMember
	AdditionalRegions []ProjectRegionDto `json:"additionalRegions,omitempty"`
	// @DataMember
	ModulesCount int `json:"modulesCount,omitempty"`
	// @DataMember
	UsersCount int `json:"usersCount,omitempty"`
	// @DataMember
	Icon *FileResourceRefDto `json:"icon,omitempty"`
	// @DataMember
	IconEnv *string `json:"iconEnv,omitempty"`
}

// @DataContract
type ProjectHealthWarningDto struct {
	// @DataMember
	Code string `json:"code"`
	// @DataMember
	Severity ProjectHealthSeverity `json:"severity,omitempty"`
	// @DataMember
	Module ApplicationModule `json:"module,omitempty"`
	// @DataMember
	Title string `json:"title"`
	// @DataMember
	Detail string `json:"detail"`
	// @DataMember
	FixPath string `json:"fixPath"`
	// @DataMember
	ItemId *string `json:"itemId,omitempty"`
}

// @DataContract
type ProjectHealthStatsDto struct {
	// @DataMember
	UsersTotal *int64 `json:"usersTotal,omitempty"`
	// @DataMember
	PeriodDays int `json:"periodDays,omitempty"`
	// @DataMember
	UsersNew30d *int64 `json:"usersNew30d,omitempty"`
	// @DataMember
	UsersNewPrev30d *int64 `json:"usersNewPrev30d,omitempty"`
	// @DataMember
	EmailsSent30d *int64 `json:"emailsSent30d,omitempty"`
	// @DataMember
	EmailsSentPrev30d *int64 `json:"emailsSentPrev30d,omitempty"`
	// @DataMember
	EmailsFailed30d *int64 `json:"emailsFailed30d,omitempty"`
	// @DataMember
	EmailsFailedPrev30d *int64 `json:"emailsFailedPrev30d,omitempty"`
	// @DataMember
	ApiCallsThisMonth *int64 `json:"apiCallsThisMonth,omitempty"`
	// @DataMember
	ApiCallsPrevMonth *int64 `json:"apiCallsPrevMonth,omitempty"`
}

// @DataContract
type ProjectHealthSkippedCheckDto struct {
	// @DataMember
	Check string `json:"check"`
	// @DataMember
	Reason string `json:"reason"`
}

// @DataContract
type ProjectHealthDto struct {
	// @DataMember
	CheckedAtUtc time.Time `json:"checkedAtUtc,omitempty"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	Warnings []ProjectHealthWarningDto `json:"warnings"`
	// @DataMember
	WarningsTotal int `json:"warningsTotal,omitempty"`
	// @DataMember
	PageNumber int `json:"pageNumber,omitempty"`
	// @DataMember
	PageSize *int `json:"pageSize,omitempty"`
	// @DataMember
	Stats ProjectHealthStatsDto `json:"stats"`
	// @DataMember
	SkippedChecks []ProjectHealthSkippedCheckDto `json:"skippedChecks"`
}

// @DataContract
type AiCreditPackCheckoutDto struct {
	// @DataMember
	Url string `json:"url"`
	// @DataMember
	SessionId string `json:"sessionId"`
	// @DataMember
	Pack string `json:"pack"`
	// @DataMember
	Credits int64 `json:"credits,omitempty"`
	// @DataMember
	PriceEuroCents int64 `json:"priceEuroCents,omitempty"`
	// @DataMember
	PurchaseId string `json:"purchaseId"`
}

// @DataContract
type ProjectAiPlansDto struct {
	// @DataMember
	Plans []AiPlanDto `json:"plans"`
	// @DataMember
	Roles []AiPlanRoleAssignmentDto `json:"roles"`
	// @DataMember
	DefaultPlanId *string `json:"defaultPlanId,omitempty"`
}

// @DataContract
type AiUsageGroupDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	LlmInputTokens int64 `json:"llmInputTokens,omitempty"`
	// @DataMember
	LlmOutputTokens int64 `json:"llmOutputTokens,omitempty"`
	// @DataMember
	EmbeddingTokens int64 `json:"embeddingTokens,omitempty"`
	// @DataMember
	RerankCalls int64 `json:"rerankCalls,omitempty"`
	// @DataMember
	TotalTokens int64 `json:"totalTokens,omitempty"`
	// @DataMember
	ChargeableTokens int64 `json:"chargeableTokens,omitempty"`
	// @DataMember
	ChargeableRerankCalls int64 `json:"chargeableRerankCalls,omitempty"`
	// @DataMember
	Credits int64 `json:"credits,omitempty"`
}

// @DataContract
type AiWalletLineDto struct {
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	Credits int64 `json:"credits,omitempty"`
	// @DataMember
	Reference *string `json:"reference,omitempty"`
	// @DataMember
	PurchasedBalance int64 `json:"purchasedBalance,omitempty"`
	// @DataMember
	IncludedUsed *int64 `json:"includedUsed,omitempty"`
	// @DataMember
	PurchasedUsed *int64 `json:"purchasedUsed,omitempty"`
	// @DataMember
	AtUtc time.Time `json:"atUtc,omitempty"`
}

// @DataContract
type ProjectAiWalletDto struct {
	// @DataMember
	Period string `json:"period"`
	// @DataMember
	IncludedCredits int64 `json:"includedCredits,omitempty"`
	// @DataMember
	PurchasedCredits int64 `json:"purchasedCredits,omitempty"`
	// @DataMember
	ConsumedCredits int64 `json:"consumedCredits,omitempty"`
	// @DataMember
	RemainingCredits int64 `json:"remainingCredits,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	Lines []AiWalletLineDto `json:"lines"`
}

// @DataContract
type ProjectAiUsageDto struct {
	// @DataMember
	Period string `json:"period"`
	// @DataMember
	Totals AiUsageGroupDto `json:"totals"`
	// @DataMember
	Assistants []AiUsageGroupDto `json:"assistants"`
	// @DataMember
	TopUsers []AiUsageGroupDto `json:"topUsers"`
	// @DataMember
	Models []AiUsageGroupDto `json:"models"`
	// @DataMember
	Wallet ProjectAiWalletDto `json:"wallet"`
}

type LanguageGapKind string

const (
	LanguageGapKindTemplate  LanguageGapKind = "Template"
	LanguageGapKindFooter                    = "Footer"
	LanguageGapKindSignature                 = "Signature"
)

// @DataContract
type TemplateLanguageGapDto struct {
	// @DataMember
	Module ApplicationModule `json:"module,omitempty"`
	// @DataMember
	Kind LanguageGapKind `json:"kind,omitempty"`
	// @DataMember
	TemplateId string `json:"templateId"`
	// @DataMember
	TemplateName string `json:"templateName"`
	// @DataMember
	MissingLanguages []string `json:"missingLanguages"`
}

type AccountTrustedDeviceDto struct {
	Id              string    `json:"id"`
	Label           string    `json:"label"`
	RememberedAtUtc time.Time `json:"rememberedAtUtc,omitempty"`
	LastUsedAtUtc   time.Time `json:"lastUsedAtUtc,omitempty"`
	ExpiresAtUtc    time.Time `json:"expiresAtUtc,omitempty"`
	IsThisDevice    bool      `json:"isThisDevice,omitempty"`
}

type AccountTeamTwoFactorMemberDto struct {
	Id                        string     `json:"id"`
	Email                     *string    `json:"email,omitempty"`
	DisplayName               *string    `json:"displayName,omitempty"`
	IsOwner                   bool       `json:"isOwner,omitempty"`
	AuthenticatorEnabled      bool       `json:"authenticatorEnabled,omitempty"`
	AuthenticatorEnabledAtUtc *time.Time `json:"authenticatorEnabledAtUtc,omitempty"`
}

type AuthType string

const (
	AuthTypeService  AuthType = "Service"
	AuthTypeEmail             = "Email"
	AuthTypeUserName          = "UserName"
	AuthTypePhone             = "Phone"
	AuthTypeGuest             = "Guest"
	AuthTypeSocial            = "Social"
)

type AccessInformationDto struct {
	Ip       *string    `json:"ip,omitempty"`
	Date     *time.Time `json:"date,omitempty"`
	TimeZone *string    `json:"timeZone,omitempty"`
}

type RegistrationDto struct {
	RegistrationInformation AccessInformationDto `json:"registrationInformation"`
}

type LoginDto struct {
	NeedChangePasswordOnNextLogin bool                  `json:"needChangePasswordOnNextLogin,omitempty"`
	LastAccessInformation         *AccessInformationDto `json:"lastAccessInformation,omitempty"`
}

type AuthStatus string

const (
	AuthStatusRegistered        AuthStatus = "Registered"
	AuthStatusPendingValidation            = "PendingValidation"
	AuthStatusInvited                      = "Invited"
	AuthStatusActive                       = "Active"
	AuthStatusUnregistered                 = "Unregistered"
	AuthStatusSuspended                    = "Suspended"
	AuthStatusInActive                     = "InActive"
	AuthStatusBlocked                      = "Blocked"
)

type AuthDto struct {
	Id                string              `json:"id"`
	Type              AuthType            `json:"type,omitempty"`
	Email             *string             `json:"email,omitempty"`
	UserName          *string             `json:"userName,omitempty"`
	Registration      *RegistrationDto    `json:"registration,omitempty"`
	Login             *LoginDto           `json:"login,omitempty"`
	GeneralInfo       *UserGeneralInfoDto `json:"generalInfo,omitempty"`
	Roles             []string            `json:"roles,omitempty"`
	PushDevices       []string            `json:"pushDevices,omitempty"`
	Tags              []string            `json:"tags,omitempty"`
	Status            AuthStatus          `json:"status,omitempty"`
	CreatedOn         time.Time           `json:"createdOn,omitempty"`
	ModifiedOn        time.Time           `json:"modifiedOn,omitempty"`
	CredentialVersion *string             `json:"credentialVersion,omitempty"`
}

// @DataContract
type TeamMemberRoleDto struct {
	// @DataMember
	RoleId string `json:"roleId"`
	// @DataMember
	Environments []string `json:"environments"`
	// @DataMember
	Projects []string `json:"projects"`
}

// @DataContract
type TeamMemberPushDeviceDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	DeviceOs string `json:"deviceOs"`
	// @DataMember
	DeviceName *string `json:"deviceName,omitempty"`
	// @DataMember
	Brand *string `json:"brand,omitempty"`
	// @DataMember
	ModelName *string `json:"modelName,omitempty"`
	// @DataMember
	OsName *string `json:"osName,omitempty"`
	// @DataMember
	OsVersion *string `json:"osVersion,omitempty"`
	// @DataMember
	AppVersion *string `json:"appVersion,omitempty"`
	// @DataMember
	UpdatedAtUtc *time.Time `json:"updatedAtUtc,omitempty"`
}

// @DataContract
type TeamMemberDetailsDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Email *string `json:"email,omitempty"`
	// @DataMember
	DisplayName *string `json:"displayName,omitempty"`
	// @DataMember
	FirstName *string `json:"firstName,omitempty"`
	// @DataMember
	LastName *string `json:"lastName,omitempty"`
	// @DataMember
	FullName *string `json:"fullName,omitempty"`
	// @DataMember
	Phone *string `json:"phone,omitempty"`
	// @DataMember
	Status AuthStatus `json:"status,omitempty"`
	// @DataMember
	IsAccountOwner bool `json:"isAccountOwner,omitempty"`
	// @DataMember
	Roles []TeamMemberRoleDto `json:"roles"`
	// @DataMember
	PushDevices []TeamMemberPushDeviceDto `json:"pushDevices"`
	// @DataMember
	CreatedOn time.Time `json:"createdOn,omitempty"`
}

type AccountPasswordPolicyDto struct {
	MinLength      int     `json:"minLength,omitempty"`
	MaxLength      *int    `json:"maxLength,omitempty"`
	MinNumbers     *int    `json:"minNumbers,omitempty"`
	MaxNumbers     *int    `json:"maxNumbers,omitempty"`
	MinUpper       *int    `json:"minUpper,omitempty"`
	MaxUpper       *int    `json:"maxUpper,omitempty"`
	MinLower       *int    `json:"minLower,omitempty"`
	MaxLower       *int    `json:"maxLower,omitempty"`
	MinSpecial     *int    `json:"minSpecial,omitempty"`
	MaxSpecial     *int    `json:"maxSpecial,omitempty"`
	AllowedSpecial *string `json:"allowedSpecial,omitempty"`
}

type AccountTeamRoleDto struct {
	Id          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	IsSystem    bool     `json:"isSystem,omitempty"`
	Policies    []string `json:"policies,omitempty"`
}

type TeamInvitationDto struct {
	Id           string              `json:"id"`
	Email        string              `json:"email"`
	Roles        []string            `json:"roles"`
	RoleProjects map[string][]string `json:"roleProjects"`
	SentOn       time.Time           `json:"sentOn,omitempty"`
	ExpiresOn    time.Time           `json:"expiresOn,omitempty"`
}

type AccountPasskeyListItemDto struct {
	CredentialId    string    `json:"credentialId"`
	FriendlyName    string    `json:"friendlyName"`
	RegisteredOnUtc time.Time `json:"registeredOnUtc,omitempty"`
	LastUsedOnUtc   time.Time `json:"lastUsedOnUtc,omitempty"`
	IsRevoked       bool      `json:"isRevoked,omitempty"`
}

// @DataContract
type AccountEmailPreferencesDto struct {
	// @DataMember
	GettingStartedTips bool `json:"gettingStartedTips,omitempty"`
	// @DataMember
	NewsAndOffers bool `json:"newsAndOffers,omitempty"`
	// @DataMember
	AlwaysSent []string `json:"alwaysSent"`
}

// @DataContract
type AiRoleDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Description string `json:"description"`
	// @DataMember
	IsSystem bool `json:"isSystem,omitempty"`
	// @DataMember
	Environments []string `json:"environments"`
}

// @DataContract
type AiProjectRolesDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Roles []AiRoleDto `json:"roles"`
}

// @DataContract
type AiServiceUserKeyDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Hint string `json:"hint"`
	// @DataMember
	IssuedAt time.Time `json:"issuedAt,omitempty"`
}

// @DataContract
type AiServiceUserDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	AccountRoles []AiRoleDto `json:"accountRoles"`
	// @DataMember
	Projects []AiProjectRolesDto `json:"projects"`
	// @DataMember
	CreatedAt time.Time `json:"createdAt,omitempty"`
	// @DataMember
	Keys []AiServiceUserKeyDto `json:"keys"`
}

// @DataContract
type ImportUserErrorDto struct {
	// @DataMember(Name="code")
	Code *string `json:"code,omitempty"`
	// @DataMember(Name="message")
	Message string `json:"message"`
}

// @DataContract
type ImportUserOutcomeDto struct {
	// @DataMember(Name="row")
	Row int `json:"row,omitempty"`
	// @DataMember(Name="login")
	Login *string `json:"login,omitempty"`
	// @DataMember(Name="outcome")
	Outcome string `json:"outcome"`
	// @DataMember(Name="userId")
	UserId *string `json:"userId,omitempty"`
	// @DataMember(Name="errors")
	Errors []ImportUserErrorDto `json:"errors"`
}

// @DataContract
type UsersImportDto struct {
	// @DataMember(Name="dryRun")
	DryRun bool `json:"dryRun,omitempty"`
	// @DataMember(Name="received")
	Received int `json:"received,omitempty"`
	// @DataMember(Name="imported")
	Imported int `json:"imported,omitempty"`
	// @DataMember(Name="valid")
	Valid int `json:"valid,omitempty"`
	// @DataMember(Name="existing")
	Existing int `json:"existing,omitempty"`
	// @DataMember(Name="invalid")
	Invalid int `json:"invalid,omitempty"`
	// @DataMember(Name="failed")
	Failed int `json:"failed,omitempty"`
	// @DataMember(Name="rows")
	Rows []ImportUserOutcomeDto `json:"rows"`
}

// @DataContract
type LoginProjectRepairDto struct {
	// @DataMember(Name="dryRun")
	DryRun bool `json:"dryRun,omitempty"`
	// @DataMember(Name="loginsWithoutProject")
	LoginsWithoutProject int `json:"loginsWithoutProject,omitempty"`
	// @DataMember(Name="loginsToRepair")
	LoginsToRepair int `json:"loginsToRepair,omitempty"`
	// @DataMember(Name="loginsRepaired")
	LoginsRepaired int `json:"loginsRepaired,omitempty"`
	// @DataMember(Name="accountLoginsSkipped")
	AccountLoginsSkipped int `json:"accountLoginsSkipped,omitempty"`
	// @DataMember(Name="otherProjectLoginsSkipped")
	OtherProjectLoginsSkipped int `json:"otherProjectLoginsSkipped,omitempty"`
	// @DataMember(Name="loginsWithoutEvidence")
	LoginsWithoutEvidence int `json:"loginsWithoutEvidence,omitempty"`
}

type ServiceUserApiKeyDto struct {
	Id            int        `json:"id,omitempty"`
	Name          string     `json:"name"`
	VisibleKey    *string    `json:"visibleKey,omitempty"`
	Scopes        []string   `json:"scopes"`
	Environment   *string    `json:"environment,omitempty"`
	CreatedDate   time.Time  `json:"createdDate,omitempty"`
	ExpiryDate    *time.Time `json:"expiryDate,omitempty"`
	CancelledDate *time.Time `json:"cancelledDate,omitempty"`
	Active        bool       `json:"active,omitempty"`
}

type GetTriggerResponse struct {
	ResponseBase
}

// @DataContract
type TriggerProjectionList struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	ActionType TriggerActionType `json:"actionType,omitempty"`
	// @DataMember
	HasPreExecuteCode bool `json:"hasPreExecuteCode,omitempty"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ManagedByWorkflowId *string `json:"managedByWorkflowId,omitempty"`
}

// @DataContract
type MembershipTriggerProjectionList struct {
	TriggerProjectionList
	// @DataMember
	Type MembershipTriggerType `json:"type,omitempty"`
	// @DataMember
	DestinationIds []string `json:"destinationIds,omitempty"`
}

// @DataContract
type MembershipTriggerEventValueDto struct {
	// @DataMember
	Key string `json:"key"`
	// @DataMember
	Owner string `json:"owner"`
	// @DataMember
	Label string `json:"label"`
	// @DataMember
	Resolver string `json:"resolver"`
}

// @DataContract
type MembershipTriggerEventValuesDto struct {
	// @DataMember
	When string `json:"when"`
	// @DataMember
	Subject *string `json:"subject,omitempty"`
	// @DataMember
	SubjectBefore *string `json:"subjectBefore,omitempty"`
	// @DataMember
	Values []MembershipTriggerEventValueDto `json:"values"`
	// @DataMember
	InitiatorNote string `json:"initiatorNote"`
}

// @DataContract
type MembershipTriggerEventsDto struct {
	// @DataMember
	Events []MembershipTriggerEventValuesDto `json:"events"`
}

type RoleListProjectionDto struct {
	ViewId      string  `json:"viewId"`
	Name        string  `json:"name"`
	DisplayName *string `json:"displayName,omitempty"`
	IsSystem    bool    `json:"isSystem,omitempty"`
	PolicyCount int     `json:"policyCount,omitempty"`
}

type PasskeySettingsDto struct {
	Enabled                       bool    `json:"enabled,omitempty"`
	CodeTtlMinutes                int     `json:"codeTtlMinutes,omitempty"`
	MaxCredentialsPerUser         int     `json:"maxCredentialsPerUser,omitempty"`
	RecoveryCodeCount             int     `json:"recoveryCodeCount,omitempty"`
	GenerateRecoveryCodesAtSignup bool    `json:"generateRecoveryCodesAtSignup,omitempty"`
	AuthenticatorAttachment       string  `json:"authenticatorAttachment"`
	AllowMagicLinkRecovery        bool    `json:"allowMagicLinkRecovery,omitempty"`
	RefreshTokenTtlDays           int     `json:"refreshTokenTtlDays,omitempty"`
	RpId                          *string `json:"rpId,omitempty"`
}

type IntegrationListProjection struct {
	ViewId                            string                `json:"viewId"`
	IntegrationName                   string                `json:"integrationName"`
	IsEnabled                         bool                  `json:"isEnabled,omitempty"`
	LastIntegrationTestAtUtc          *time.Time            `json:"lastIntegrationTestAtUtc,omitempty"`
	LastIntegrationTestSucceeded      *bool                 `json:"lastIntegrationTestSucceeded,omitempty"`
	LastIntegrationTestErrors         IReadOnlyList[string] `json:"lastIntegrationTestErrors"`
	HumanDeliveryConfirmedAtUtc       *time.Time            `json:"humanDeliveryConfirmedAtUtc,omitempty"`
	RequiresHumanDeliveryConfirmation bool                  `json:"requiresHumanDeliveryConfirmation,omitempty"`
}

type MembershipIntegrationListProjection struct {
	IntegrationListProjection
	// @DataMember
	Provider MembershipProvider `json:"provider,omitempty"`
}

// @DataContract
type ExecutionIdentityUsageDto struct {
	// @DataMember
	Triggers int `json:"triggers,omitempty"`
	// @DataMember
	Tasks int `json:"tasks,omitempty"`
	// @DataMember
	Workflows int `json:"workflows,omitempty"`
}

// @DataContract
type ExecutionIdentityDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	IsDefault bool `json:"isDefault,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	RoleIds []string `json:"roleIds"`
	// @DataMember
	CanAssign bool `json:"canAssign,omitempty"`
	// @DataMember
	UsedBy ExecutionIdentityUsageDto `json:"usedBy"`
}

// @DataContract
type MembershipMessageTemplateDto struct {
	// @DataMember
	Id *string `json:"id,omitempty"`
}

// @DataContract
type MembershipEmailActionSettingsDto struct {
	// @DataMember
	SendEmail bool `json:"sendEmail,omitempty"`
	// @DataMember
	Template *MembershipMessageTemplateDto `json:"template,omitempty"`
	// @DataMember
	Callback *string `json:"callback,omitempty"`
}

// @DataContract
type MembershipEmailPreferencesDto struct {
	// @DataMember
	RegistrationViaEmail *MembershipEmailActionSettingsDto `json:"registrationViaEmail,omitempty"`
	// @DataMember
	VerificationViaEmail *MembershipEmailActionSettingsDto `json:"verificationViaEmail,omitempty"`
	// @DataMember
	PasswordResetViaEmail *MembershipEmailActionSettingsDto `json:"passwordResetViaEmail,omitempty"`
	// @DataMember
	InvitationViaEmail *MembershipEmailActionSettingsDto `json:"invitationViaEmail,omitempty"`
	// @DataMember
	DeactivationViaEmail *MembershipEmailActionSettingsDto `json:"deactivationViaEmail,omitempty"`
	// @DataMember
	PasswordChangedViaEmail *MembershipEmailActionSettingsDto `json:"passwordChangedViaEmail,omitempty"`
}

// @DataContract
type PasswordComplexityDto struct {
	// @DataMember
	MinLength int `json:"minLength,omitempty"`
	// @DataMember
	MaxLength *int `json:"maxLength,omitempty"`
	// @DataMember
	MinNumbers *int `json:"minNumbers,omitempty"`
	// @DataMember
	MaxNumbers *int `json:"maxNumbers,omitempty"`
	// @DataMember
	MinUpper *int `json:"minUpper,omitempty"`
	// @DataMember
	MaxUpper *int `json:"maxUpper,omitempty"`
	// @DataMember
	MinLower *int `json:"minLower,omitempty"`
	// @DataMember
	MaxLower *int `json:"maxLower,omitempty"`
	// @DataMember
	MinSpecial *int `json:"minSpecial,omitempty"`
	// @DataMember
	MaxSpecial *int `json:"maxSpecial,omitempty"`
	// @DataMember
	AllowedSpecial *string `json:"allowedSpecial,omitempty"`
}

// @DataContract
type MembershipAuthorizationViewDto struct {
	// @DataMember
	EmailPreferences *MembershipEmailPreferencesDto `json:"emailPreferences,omitempty"`
	// @DataMember
	UserRegistersAsRole *string `json:"userRegistersAsRole,omitempty"`
	// @DataMember
	GuestRegistersAsRole *string `json:"guestRegistersAsRole,omitempty"`
	// @DataMember
	AllowedRegisterRoles []string `json:"allowedRegisterRoles,omitempty"`
	// @DataMember
	AllowedProviderRegisterRoles []string `json:"allowedProviderRegisterRoles,omitempty"`
	// @DataMember
	ResetPasswordTokenExpiration *int `json:"resetPasswordTokenExpiration,omitempty"`
	// @DataMember
	InvitationExpiration *int `json:"invitationExpiration,omitempty"`
	// @DataMember
	EmailVerificationExpiration *int `json:"emailVerificationExpiration,omitempty"`
	// @DataMember
	DeactivationExpiration *int `json:"deactivationExpiration,omitempty"`
	// @DataMember
	DefaultSubscribeToNews bool `json:"defaultSubscribeToNews,omitempty"`
	// @DataMember
	PasswordComplexity *PasswordComplexityDto `json:"passwordComplexity,omitempty"`
	// @DataMember
	DefaultRoles []string `json:"defaultRoles,omitempty"`
	// @DataMember
	AllowedRegistrationRoles []string `json:"allowedRegistrationRoles,omitempty"`
	// @DataMember
	AllowGuestUsers bool `json:"allowGuestUsers,omitempty"`
	// @DataMember
	GuestCleanupPeriodDays *int `json:"guestCleanupPeriodDays,omitempty"`
	// @DataMember
	AllowEmailRegistration bool `json:"allowEmailRegistration,omitempty"`
	// @DataMember
	AllowUsernameRegistration bool `json:"allowUsernameRegistration,omitempty"`
	// @DataMember
	InviteOnly bool `json:"inviteOnly,omitempty"`
	// @DataMember
	AllowAnyoneToSignUp bool `json:"allowAnyoneToSignUp,omitempty"`
	// @DataMember
	WelcomeEmailTriggers []string `json:"welcomeEmailTriggers"`
	// @DataMember
	RequireEmailVerification bool `json:"requireEmailVerification,omitempty"`
}

// @DataContract
type MembershipEmailTokenDto struct {
	// @DataMember
	Token string `json:"token"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	Source *string `json:"source,omitempty"`
	// @DataMember
	Reason *string `json:"reason,omitempty"`
	// @DataMember
	IsHelper bool `json:"isHelper,omitempty"`
	// @DataMember
	Resolver *MembershipTokenBindingDto `json:"resolver,omitempty"`
	// @DataMember
	HasValue bool `json:"hasValue,omitempty"`
}

// @DataContract
type MembershipEventFieldDto struct {
	// @DataMember
	Key string `json:"key"`
	// @DataMember
	Label string `json:"label"`
}

// @DataContract
type MembershipEmailBindingsDto struct {
	// @DataMember
	Event string `json:"event"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	TemplateId *string `json:"templateId,omitempty"`
	// @DataMember
	TemplateName *string `json:"templateName,omitempty"`
	// @DataMember
	IsBuiltIn bool `json:"isBuiltIn,omitempty"`
	// @DataMember
	WithoutValueCount int `json:"withoutValueCount,omitempty"`
	// @DataMember
	Tokens []MembershipEmailTokenDto `json:"tokens"`
	// @DataMember
	Fields []MembershipEventFieldDto `json:"fields"`
}

// @DataContract
type MembershipCredentialsSettingsDto struct {
	// @DataMember
	AllowUsernames bool `json:"allowUsernames,omitempty"`
}

// @DataContract
type MembershipAuthenticationViewDto struct {
	// @DataMember
	CredentialsSettings *MembershipCredentialsSettingsDto `json:"credentialsSettings,omitempty"`
	// @DataMember
	Flows []string `json:"flows"`
	// @DataMember
	AppReturnUrls []string `json:"appReturnUrls"`
}

// @DataContract
type SchemaTriggerProjectionList struct {
	TriggerProjectionList
	// @DataMember
	Type SchemaTriggerType `json:"type,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
}

type DataSchemaDto struct {
	// @DataMember
	Json string `json:"json"`
	// @DataMember
	Fields []interface{} `json:"fields"`
}

type VisualSchemaDto struct {
	// @DataMember
	Json string `json:"json"`
}

type TaxonomyDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Slug *string `json:"slug,omitempty"`
	// @DataMember
	ParentId *string `json:"parentId,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
	// @DataMember
	TermsMetaDataSchema *DataSchemaDto `json:"termsMetaDataSchema,omitempty"`
	// @DataMember
	TermsMetaVisualSchema *VisualSchemaDto `json:"termsMetaVisualSchema,omitempty"`
	// @DataMember
	Dependencies []string `json:"dependencies,omitempty"`
}

type TaxonomyRef struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Name *string `json:"name,omitempty"`
}

type TaxonomyListProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	TaxonomyName string `json:"taxonomyName"`
	// @DataMember
	TaxonomySlug string `json:"taxonomySlug"`
	// @DataMember
	ParentId *string `json:"parentId,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Dependencies []string `json:"dependencies,omitempty"`
	// @DataMember
	ParentName *string `json:"parentName,omitempty"`
	// @DataMember
	DependencyRefs []TaxonomyRef `json:"dependencyRefs,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
}

type TermMultiParentDto struct {
	// @DataMember
	TaxonomyId string `json:"taxonomyId"`
	// @DataMember
	ParentId string `json:"parentId"`
	// @DataMember
	Name *string `json:"name,omitempty"`
	// @DataMember
	Names map[string]string `json:"names,omitempty"`
}

type TermTreeDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	TaxonomyId *string `json:"taxonomyId,omitempty"`
	// @DataMember
	TaxonomyName *string `json:"taxonomyName,omitempty"`
	// @DataMember
	ParentId *string `json:"parentId,omitempty"`
	// @DataMember
	Order *int `json:"order,omitempty"`
	// @DataMember
	Name *string `json:"name,omitempty"`
	// @DataMember
	Names map[string]string `json:"names,omitempty"`
	// @DataMember
	Slug *string `json:"slug,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Descriptions map[string]string `json:"descriptions,omitempty"`
	// @DataMember
	MultiParents []TermMultiParentDto `json:"multiParents,omitempty"`
	// @DataMember
	Meta *interface{} `json:"meta,omitempty"`
	// @DataMember
	Children []TermTreeDto `json:"children,omitempty"`
}

type TaxonomyTreeDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	TaxonomyName string `json:"taxonomyName"`
	// @DataMember
	TaxonomySlug string `json:"taxonomySlug"`
	// @DataMember
	ParentId *string `json:"parentId,omitempty"`
	// @DataMember
	Children []TaxonomyTreeDto `json:"children,omitempty"`
	// @DataMember
	Terms []TermTreeDto `json:"terms,omitempty"`
}

type TermDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	TaxonomyId *string `json:"taxonomyId,omitempty"`
	// @DataMember
	TaxonomyName *string `json:"taxonomyName,omitempty"`
	// @DataMember
	ParentId *string `json:"parentId,omitempty"`
	// @DataMember
	Order *int `json:"order,omitempty"`
	// @DataMember
	Name *string `json:"name,omitempty"`
	// @DataMember
	Names map[string]string `json:"names,omitempty"`
	// @DataMember
	Slug *string `json:"slug,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Descriptions map[string]string `json:"descriptions,omitempty"`
	// @DataMember
	MultiParents []TermMultiParentDto `json:"multiParents,omitempty"`
	// @DataMember
	Meta *interface{} `json:"meta,omitempty"`
	// @DataMember
	Origin *string `json:"origin,omitempty"`
}

// @DataContract
type AppliedTaxonomyDto struct {
	// @DataMember
	CatalogId string `json:"catalogId"`
	// @DataMember
	Id *string `json:"id,omitempty"`
	// @DataMember
	Slug string `json:"slug"`
	// @DataMember
	Title string `json:"title"`
	// @DataMember
	Action string `json:"action"`
	// @DataMember
	TermsCreated int `json:"termsCreated,omitempty"`
}

// @DataContract
type AppliedCollectionDto struct {
	// @DataMember
	Entity string `json:"entity"`
	// @DataMember
	Id *string `json:"id,omitempty"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Title string `json:"title"`
	// @DataMember
	Action string `json:"action"`
	// @DataMember
	Published bool `json:"published,omitempty"`
	// @DataMember
	LinkedFields []string `json:"linkedFields"`
}

// @DataContract
type EndUserOwnRecordsRowDto struct {
	// @DataMember(Name="schemaId")
	SchemaId string `json:"schemaId"`
	// @DataMember(Name="schemaName")
	SchemaName string `json:"schemaName"`
	// @DataMember(Name="hasRecordOwner")
	HasRecordOwner bool `json:"hasRecordOwner,omitempty"`
	// @DataMember(Name="endUserOwnRecords")
	EndUserOwnRecords bool `json:"endUserOwnRecords,omitempty"`
	// @DataMember(Name="action")
	Action string `json:"action"`
}

// @DataContract
type EndUserOwnRecordsReportDto struct {
	// @DataMember(Name="dryRun")
	DryRun bool `json:"dryRun,omitempty"`
	// @DataMember(Name="env")
	Env string `json:"env"`
	// @DataMember(Name="schemas")
	Schemas []EndUserOwnRecordsRowDto `json:"schemas"`
}

type SchemaDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	SchemaName string `json:"schemaName"`
	// @DataMember
	SchemaSlug *string `json:"schemaSlug,omitempty"`
	// @DataMember
	Version int `json:"version,omitempty"`
	// @DataMember
	MetaSchemaVersion int `json:"metaSchemaVersion,omitempty"`
	// @DataMember
	DataSchema DataSchemaDto `json:"dataSchema"`
	// @DataMember
	VisualSchema VisualSchemaDto `json:"visualSchema"`
	// @DataMember
	PublishedAt time.Time `json:"publishedAt,omitempty"`
	// @DataMember
	Settings *SchemaSettingsDto `json:"settings,omitempty"`
	// @DataMember
	Embed *SchemaEmbedSettingsDto `json:"embed,omitempty"`
	// @DataMember
	Triggers []TriggerDto `json:"triggers,omitempty"`
}

type SchemaListProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	SchemaName string `json:"schemaName"`
	// @DataMember
	SchemaTitle string `json:"schemaTitle"`
	// @DataMember
	LatestVersion *int `json:"latestVersion,omitempty"`
	// @DataMember
	HasDraft bool `json:"hasDraft,omitempty"`
	// @DataMember
	MetaSchemaVersion int `json:"metaSchemaVersion,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
}

type SchemaDraftDto struct {
	// @DataMember
	DataSchema DataSchemaDto `json:"dataSchema"`
	// @DataMember
	VisualSchema VisualSchemaDto `json:"visualSchema"`
	// @DataMember
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

type SchemaIndexDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Keys []string `json:"keys"`
	// @DataMember
	Unique bool `json:"unique,omitempty"`
	// @DataMember
	Reason string `json:"reason"`
	// @DataMember
	Field string `json:"field"`
}

type SchemaIndexIntegrationStatusDto struct {
	// @DataMember
	IntegrationId string `json:"integrationId"`
	// @DataMember
	State string `json:"state"`
	// @DataMember
	Wanted []SchemaIndexDto `json:"wanted"`
	// @DataMember
	Created []string `json:"created"`
	// @DataMember
	Dropped []string `json:"dropped"`
	// @DataMember
	OverCap []SchemaIndexDto `json:"overCap"`
	// @DataMember
	RefusedReason *string `json:"refusedReason,omitempty"`
	// @DataMember
	LastRunUtc time.Time `json:"lastRunUtc,omitempty"`
}

type SchemaIndexStatusDto struct {
	// @DataMember
	SchemaId string `json:"schemaId"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	Collection string `json:"collection"`
	// @DataMember
	State string `json:"state"`
	// @DataMember
	Integrations []SchemaIndexIntegrationStatusDto `json:"integrations"`
	// @DataMember
	LastRunUtc time.Time `json:"lastRunUtc,omitempty"`
}

type SchemaDiffDto struct {
	// @DataMember
	FromVersion int `json:"fromVersion,omitempty"`
	// @DataMember
	ToVersion int `json:"toVersion,omitempty"`
	// @DataMember
	Added []string `json:"added"`
	// @DataMember
	Removed []string `json:"removed"`
	// @DataMember
	TypeChanged []string `json:"typeChanged"`
	// @DataMember
	ValidatorTightened []string `json:"validatorTightened"`
}

type SchemaVersionSummaryDto struct {
	// @DataMember
	Version int `json:"version,omitempty"`
	// @DataMember
	MetaSchemaVersion int `json:"metaSchemaVersion,omitempty"`
	// @DataMember
	PublishedAt time.Time `json:"publishedAt,omitempty"`
}

type CollectionIndexKeyDto struct {
	// @DataMember
	Field string `json:"field"`
	// @DataMember
	Order int `json:"order,omitempty"`
}

type CollectionIndexDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Keys []CollectionIndexKeyDto `json:"keys"`
	// @DataMember
	CreatedByNorbix bool `json:"createdByNorbix,omitempty"`
}

// @DataContract
type SeedCollectionReportItemDto struct {
	// @DataMember
	CollectionName string `json:"collectionName"`
	// @DataMember
	Requested int `json:"requested,omitempty"`
	// @DataMember
	Inserted int `json:"inserted,omitempty"`
	// @DataMember
	Ids []string `json:"ids"`
	// @DataMember
	Errors []string `json:"errors"`
}

// @DataContract
type SeedCollectionRecordsResultDto struct {
	// @DataMember
	InsertOrder []string `json:"insertOrder"`
	// @DataMember
	Report []SeedCollectionReportItemDto `json:"report"`
}

type DatabaseIntegrationListProjection struct {
	IntegrationListProjection
	// @DataMember
	Provider DatabaseProvider `json:"provider,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
}

// @DataContract
type FlexTierDto struct {
	// @DataMember
	Code string `json:"code"`
	// @DataMember
	Step int `json:"step,omitempty"`
	// @DataMember
	DisplayName string `json:"displayName"`
}

// @DataContract
type NetworkAddressesDto struct {
	// @DataMember
	RegionCode string `json:"regionCode"`
	// @DataMember
	Addresses []string `json:"addresses"`
}

type MongoDbAggregateListProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	SchemaViewId string `json:"schemaViewId"`
}

// @DataContract
type FilesTriggerProjectionList struct {
	TriggerProjectionList
	// @DataMember
	Type FilesTriggerType `json:"type,omitempty"`
	// @DataMember
	Folder *string `json:"folder,omitempty"`
}

type FilesIntegrationListProjection struct {
	IntegrationListProjection
	// @DataMember
	Provider FileProvider `json:"provider,omitempty"`
}

type IntegrationSecretDto struct {
	Key        string `json:"key"`
	Field      string `json:"field"`
	IsSet      bool   `json:"isSet,omitempty"`
	IsOptional bool   `json:"isOptional,omitempty"`
}

type KeylessIntegrationSetupTemplate struct {
	Kind     string `json:"kind"`
	FileName string `json:"fileName"`
	Content  string `json:"content"`
}

// @DataContract
type NotificationModuleDependencyItemDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	ViewId *string `json:"viewId,omitempty"`
	// @DataMember
	Category *string `json:"category,omitempty"`
}

// @DataContract
type NotificationModuleDisableDependenciesDto struct {
	// @DataMember
	Triggers []NotificationModuleDependencyItemDto `json:"triggers"`
	// @DataMember
	SchedulerTasks []NotificationModuleDependencyItemDto `json:"schedulerTasks"`
	// @DataMember
	InFlightCampaigns []NotificationModuleDependencyItemDto `json:"inFlightCampaigns"`
	// @DataMember
	MembershipSettings []NotificationModuleDependencyItemDto `json:"membershipSettings"`
}

// @DataContract
type TestEmailValidationItemDto struct {
	// @DataMember
	Address string `json:"address"`
	// @DataMember
	Verdict string `json:"verdict"`
	// @DataMember
	Reason *string `json:"reason,omitempty"`
	// @DataMember
	Score *float64 `json:"score,omitempty"`
}

// @DataContract
type TemplateListProjection struct {
	// @DataMember
	Id *string `json:"id,omitempty"`
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	TemplateName string `json:"templateName"`
	// @DataMember
	IsActive bool `json:"isActive,omitempty"`
	// @DataMember
	Type CommunicationChannel `json:"type,omitempty"`
	// @DataMember
	Tags []string `json:"tags,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
}

type EmailTemplateListProjection struct {
	TemplateListProjection
	HasAttachments bool                  `json:"hasAttachments,omitempty"`
	Languages      IReadOnlyList[string] `json:"languages"`
}

// @DataContract
type MjmlParseError struct {
	// @DataMember(Name="line")
	Line int `json:"line,omitempty"`
	// @DataMember(Name="message")
	Message *string `json:"message,omitempty"`
	// @DataMember(Name="tagName")
	TagName *string `json:"tagName,omitempty"`
	// @DataMember(Name="formattedMessage")
	FormattedMessage *string `json:"formattedMessage,omitempty"`
}

// @DataContract
type HtmlFromMjmlResponse struct {
	// @DataMember(Name="html")
	Html string `json:"html"`
	// @DataMember(Name="errors")
	Errors []MjmlParseError `json:"errors"`
}

type SystemEmailTemplateListProjection struct {
	EmailTemplateListProjection
	// @DataMember
	ImagePreview *string `json:"imagePreview,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Theme *SystemEmailTemplateTheme `json:"theme,omitempty"`
	// @DataMember
	SystemTags []string `json:"systemTags,omitempty"`
}

// @DataContract
type EmailSignatureDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	DisplayName *string `json:"displayName,omitempty"`
	// @DataMember
	Translations []TranslationDto `json:"translations"`
}

// @DataContract
type ListItemProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	DisplayName *string `json:"displayName,omitempty"`
}

// @DataContract
type ListItemWithTranslationsProjection struct {
	ListItemProjection
	// @DataMember
	Translations []string `json:"translations"`
}

// @DataContract
type EmailFooterDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	DisplayName *string `json:"displayName,omitempty"`
	// @DataMember
	Translations []TranslationDto `json:"translations"`
}

type EmailSettings struct {
	Signatures *IList[EmailSignatureDto] `json:"signatures,omitempty"`
	Footers    *IList[EmailFooterDto]    `json:"footers,omitempty"`
}

// @DataContract
type DomainHealthRecordItemDto struct {
	// @DataMember
	Record string `json:"record"`
	// @DataMember
	Value string `json:"value"`
}

type EmailIntegrationListProjection struct {
	IntegrationListProjection
	EmailProvider      EmailProvider `json:"emailProvider,omitempty"`
	SenderEmailAddress string        `json:"senderEmailAddress"`
	SenderDisplayName  *string       `json:"senderDisplayName,omitempty"`
}

type EmailLinkPreferencesDto struct {
	EmailAddress              *string  `json:"emailAddress,omitempty"`
	UnsubscribedFromMarketing bool     `json:"unsubscribedFromMarketing,omitempty"`
	BlockReasons              []string `json:"blockReasons"`
}

// @DataContract
type EmailClickResultDto struct {
	// @DataMember
	Index int `json:"index,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	Reason *string `json:"reason,omitempty"`
	// @DataMember
	Flag *string `json:"flag,omitempty"`
	// @DataMember
	FlagReason *string `json:"flagReason,omitempty"`
	// @DataMember
	CampaignId *string `json:"campaignId,omitempty"`
	// @DataMember
	NotificationId *string `json:"notificationId,omitempty"`
	// @DataMember
	LinkIndex *int `json:"linkIndex,omitempty"`
	// @DataMember
	To []string `json:"to,omitempty"`
}

// @DataContract
type SmsTemplateListProjection struct {
	TemplateListProjection
	// @DataMember
	Languages []string `json:"languages"`
}

type SmsSettings struct {
}

type SmsIntegrationListProjection struct {
	IntegrationListProjection
	// @DataMember
	Provider SmsProvider `json:"provider,omitempty"`
}

// @DataContract
type WorkflowVersionSummaryDto struct {
	// @DataMember
	Version int `json:"version,omitempty"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	StepCount int `json:"stepCount,omitempty"`
	// @DataMember
	PublishedAt time.Time `json:"publishedAt,omitempty"`
	// @DataMember
	PublishedByAuthId *string `json:"publishedByAuthId,omitempty"`
}

// @DataContract
type WorkflowValidationIssueDto struct {
	// @DataMember
	Code string `json:"code"`
	// @DataMember
	Message string `json:"message"`
	// @DataMember
	Path *string `json:"path,omitempty"`
	// @DataMember
	StepId *string `json:"stepId,omitempty"`
	// @DataMember
	Line *int `json:"line,omitempty"`
	// @DataMember
	Column *int `json:"column,omitempty"`
}

// @DataContract
type WorkflowDto struct {
	// @DataMember
	WorkflowId string `json:"workflowId"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	Definition WorkflowDefinitionDto `json:"definition"`
	// @DataMember
	Version int `json:"version,omitempty"`
	// @DataMember
	IsPublished bool `json:"isPublished,omitempty"`
	// @DataMember
	HasDraft bool `json:"hasDraft,omitempty"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	DisabledReason *string `json:"disabledReason,omitempty"`
	// @DataMember
	DraftUpdatedAt *time.Time `json:"draftUpdatedAt,omitempty"`
	// @DataMember
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	// @DataMember
	CreatedAt time.Time `json:"createdAt,omitempty"`
	// @DataMember
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
	// @DataMember
	SavedByAuthId *string `json:"savedByAuthId,omitempty"`
	// @DataMember
	Versions []WorkflowVersionSummaryDto `json:"versions"`
	// @DataMember
	Warnings []WorkflowValidationIssueDto `json:"warnings"`
	// @DataMember
	Canvas *string `json:"canvas,omitempty"`
}

// @DataContract
type WorkflowStepDiffDto struct {
	// @DataMember
	StepId string `json:"stepId"`
	// @DataMember
	Paths []string `json:"paths"`
}

// @DataContract
type WorkflowVersionDiffDto struct {
	// @DataMember
	FromVersion int `json:"fromVersion,omitempty"`
	// @DataMember
	ToVersion int `json:"toVersion,omitempty"`
	// @DataMember
	AddedSteps []string `json:"addedSteps"`
	// @DataMember
	RemovedSteps []string `json:"removedSteps"`
	// @DataMember
	ChangedSteps []WorkflowStepDiffDto `json:"changedSteps"`
	// @DataMember
	ChangedFields []string `json:"changedFields"`
}

// @DataContract
type WorkflowPortOutputDto struct {
	// @DataMember
	Format string `json:"format"`
	// @DataMember
	Collection *string `json:"collection,omitempty"`
	// @DataMember
	Choices []string `json:"choices"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Value *string `json:"value,omitempty"`
}

// @DataContract
type WorkflowPortInputDto struct {
	// @DataMember
	From string `json:"from"`
	// @DataMember
	Exit string `json:"exit"`
	// @DataMember
	Format string `json:"format"`
	// @DataMember
	Collection *string `json:"collection,omitempty"`
}

// @DataContract
type WorkflowPortUsedDto struct {
	// @DataMember
	StepId string `json:"stepId"`
	// @DataMember
	Format string `json:"format"`
	// @DataMember
	Collection *string `json:"collection,omitempty"`
}

// @DataContract
type WorkflowPortTakeDto struct {
	// @DataMember
	Field string `json:"field"`
	// @DataMember
	Accepts []string `json:"accepts"`
}

// @DataContract
type WorkflowStepPortsDto struct {
	// @DataMember
	StepId string `json:"stepId"`
	// @DataMember
	Inputs []WorkflowPortInputDto `json:"inputs"`
	// @DataMember
	Output WorkflowPortOutputDto `json:"output"`
	// @DataMember
	Uses []WorkflowPortUsedDto `json:"uses"`
	// @DataMember
	Takes []WorkflowPortTakeDto `json:"takes"`
}

// @DataContract
type WorkflowPortsDto struct {
	// @DataMember
	Start WorkflowPortOutputDto `json:"start"`
	// @DataMember
	StartEvent *string `json:"startEvent,omitempty"`
	// @DataMember
	Steps []WorkflowStepPortsDto `json:"steps"`
}

// @DataContract
type WorkflowLastRunDto struct {
	// @DataMember
	RunId string `json:"runId"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
}

// @DataContract
type WorkflowListProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	WorkflowId string `json:"workflowId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	Version int `json:"version,omitempty"`
	// @DataMember
	IsPublished bool `json:"isPublished,omitempty"`
	// @DataMember
	HasDraft bool `json:"hasDraft,omitempty"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	DisabledReason *string `json:"disabledReason,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
	// @DataMember
	LastRun *WorkflowLastRunDto `json:"lastRun,omitempty"`
	// @DataMember
	WaitingRuns int `json:"waitingRuns,omitempty"`
}

// @DataContract
type WorkflowStepKindSchemaDto struct {
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	Description string `json:"description"`
	// @DataMember
	ConfigSchema map[string]interface{} `json:"configSchema,omitempty"`
	// @DataMember
	OutputSchema map[string]interface{} `json:"outputSchema,omitempty"`
	// @DataMember
	OutputFormats []string `json:"outputFormats"`
	// @DataMember
	OutputDescription *string `json:"outputDescription,omitempty"`
	// @DataMember
	Requires []string `json:"requires"`
}

// @DataContract
type WorkflowBindingFamilyDto struct {
	// @DataMember
	Family string `json:"family"`
	// @DataMember
	Description string `json:"description"`
}

// @DataContract
type WorkflowFormatDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Label string `json:"label"`
	// @DataMember
	Description string `json:"description"`
}

// @DataContract
type WorkflowStartOutputDto struct {
	// @DataMember
	Source string `json:"source"`
	// @DataMember
	Event *string `json:"event,omitempty"`
	// @DataMember
	Format string `json:"format"`
	// @DataMember
	Reads []string `json:"reads"`
	// @DataMember
	Description string `json:"description"`
}

// @DataContract
type WorkflowSchemaDto struct {
	// @DataMember
	SchemaVersion string `json:"schemaVersion"`
	// @DataMember
	Definition map[string]interface{} `json:"definition"`
	// @DataMember
	StepKinds []WorkflowStepKindSchemaDto `json:"stepKinds"`
	// @DataMember
	Bindings []WorkflowBindingFamilyDto `json:"bindings"`
	// @DataMember
	Formats []WorkflowFormatDto `json:"formats"`
	// @DataMember
	StartEvents []WorkflowStartOutputDto `json:"startEvents"`
	// @DataMember
	TriggerSchemas map[string]interface{} `json:"triggerSchemas"`
}

// @DataContract
type MarketplaceListingProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	Slug string `json:"slug"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	Vendor string `json:"vendor"`
	// @DataMember
	Category MarketplaceCategory `json:"category,omitempty"`
	// @DataMember
	Transport MarketplaceTransport `json:"transport,omitempty"`
	// @DataMember
	IconUrl *string `json:"iconUrl,omitempty"`
	// @DataMember
	IsOfficial bool `json:"isOfficial,omitempty"`
	// @DataMember
	Tags IReadOnlyList[string] `json:"tags"`
	// @DataMember
	FunctionCount int `json:"functionCount,omitempty"`
	// @DataMember
	Availability MarketplaceAvailability `json:"availability,omitempty"`
	// @DataMember
	Kind MarketplaceListingKind `json:"kind,omitempty"`
	// @DataMember
	VideoUrl *string `json:"videoUrl,omitempty"`
}

// @DataContract
type MarketplaceAccessCustomPolicyDto struct {
	// @DataMember
	PolicyId string `json:"policyId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	UsedByRoles int `json:"usedByRoles,omitempty"`
}

// @DataContract
type MarketplaceAccessRoleDto struct {
	// @DataMember
	RoleId string `json:"roleId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Scope string `json:"scope"`
	// @DataMember
	IsSystem bool `json:"isSystem,omitempty"`
	// @DataMember
	Fixed bool `json:"fixed,omitempty"`
	// @DataMember
	Package MarketplaceAccessLevel `json:"package,omitempty"`
	// @DataMember
	IsCustom bool `json:"isCustom,omitempty"`
	// @DataMember
	Manage bool `json:"manage,omitempty"`
	// @DataMember
	Custom IReadOnlyList[MarketplaceAccessCustomPolicyDto] `json:"custom"`
	// @DataMember
	DefaultNotApplied *string `json:"defaultNotApplied,omitempty"`
	// @DataMember
	CanChange bool `json:"canChange,omitempty"`
}

// @DataContract
type MarketplaceAccessPackageDto struct {
	// @DataMember
	Kind MarketplaceAccessLevel `json:"kind,omitempty"`
	// @DataMember
	PolicyId string `json:"policyId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Exists bool `json:"exists,omitempty"`
}

// @DataContract
type MarketplaceAccessToolDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	ReadOnly bool `json:"readOnly,omitempty"`
	// @DataMember
	Grantable bool `json:"grantable,omitempty"`
	// @DataMember
	Curated bool `json:"curated,omitempty"`
	// @DataMember
	ExcludedFromFullAccess bool `json:"excludedFromFullAccess,omitempty"`
}

// @DataContract
type MarketplaceAccessFunctionDto struct {
	// @DataMember
	FunctionId string `json:"functionId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	FunctionKey string `json:"functionKey"`
}

// @DataContract
type MarketplaceIntegrationListProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	IntegrationName string `json:"integrationName"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	ListingViewId string `json:"listingViewId"`
	// @DataMember
	Vendor string `json:"vendor"`
	// @DataMember
	Category MarketplaceCategory `json:"category,omitempty"`
	// @DataMember
	Transport MarketplaceTransport `json:"transport,omitempty"`
	// @DataMember
	LastIntegrationTestAtUtc *time.Time `json:"lastIntegrationTestAtUtc,omitempty"`
	// @DataMember
	LastIntegrationTestSucceeded *bool `json:"lastIntegrationTestSucceeded,omitempty"`
	// @DataMember
	LastIntegrationTestErrors IReadOnlyList[string] `json:"lastIntegrationTestErrors"`
	// @DataMember
	HumanDeliveryConfirmedAtUtc *time.Time `json:"humanDeliveryConfirmedAtUtc,omitempty"`
	// @DataMember
	RequiresHumanDeliveryConfirmation bool `json:"requiresHumanDeliveryConfirmation,omitempty"`
	// @DataMember
	SignedIn bool `json:"signedIn,omitempty"`
	// @DataMember
	SignedInAt *time.Time `json:"signedInAt,omitempty"`
}

// @DataContract
type MarketplaceMcpToolDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Title *string `json:"title,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	InputSchema string `json:"inputSchema"`
	// @DataMember
	ReadOnlyHint *bool `json:"readOnlyHint,omitempty"`
	// @DataMember
	DestructiveHint *bool `json:"destructiveHint,omitempty"`
}

// @DataContract
type MarketplaceAccessChangesDto struct {
	// @DataMember
	ReadOnlyAdded IReadOnlyList[string] `json:"readOnlyAdded"`
	// @DataMember
	ReadOnlyRemoved IReadOnlyList[string] `json:"readOnlyRemoved"`
	// @DataMember
	NotGrantable IReadOnlyList[string] `json:"notGrantable"`
	// @DataMember
	ReadOnlyHintOverridden IReadOnlyList[string] `json:"readOnlyHintOverridden"`
	// @DataMember
	ExcludedFromFullAccess IReadOnlyList[string] `json:"excludedFromFullAccess"`
}

// @DataContract
type MarketplaceFunctionProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	IntegrationViewId string `json:"integrationViewId"`
	// @DataMember
	FunctionKey string `json:"functionKey"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	MappingCount int `json:"mappingCount,omitempty"`
}

// @DataContract
type MarketplaceFunctionRunDto struct {
	// @DataMember
	FiredAt time.Time `json:"firedAt,omitempty"`
	// @DataMember
	Event string `json:"event"`
	// @DataMember
	Source string `json:"source"`
	// @DataMember
	FunctionId string `json:"functionId"`
	// @DataMember
	RunAsUserId *string `json:"runAsUserId,omitempty"`
	// @DataMember
	Succeeded bool `json:"succeeded,omitempty"`
	// @DataMember
	Status *string `json:"status,omitempty"`
	// @DataMember
	DurationMs *int64 `json:"durationMs,omitempty"`
	// @DataMember
	Error *string `json:"error,omitempty"`
	// @DataMember
	VendorRequestId *string `json:"vendorRequestId,omitempty"`
	// @DataMember
	CorrelationId *string `json:"correlationId,omitempty"`
	// @DataMember
	HasDetails bool `json:"hasDetails,omitempty"`
	// @DataMember
	TriggerId *string `json:"triggerId,omitempty"`
	// @DataMember
	TaskId *string `json:"taskId,omitempty"`
	// @DataMember
	Input *string `json:"input,omitempty"`
	// @DataMember
	IntegrationId *string `json:"integrationId,omitempty"`
	// @DataMember
	ToolName *string `json:"toolName,omitempty"`
}

type CodeIntegrationListProjection struct {
	IntegrationListProjection
	// @DataMember
	Provider CodeProvider `json:"provider,omitempty"`
}

// @DataContract
type CodeFunctionDescriptorDto struct {
	// @DataMember
	FunctionId string `json:"functionId"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	Runtime *string `json:"runtime,omitempty"`
	// @DataMember
	Region *string `json:"region,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	LastModified *time.Time `json:"lastModified,omitempty"`
	// @DataMember
	Tags map[string]string `json:"tags,omitempty"`
	// @DataMember
	Arn *string `json:"arn,omitempty"`
}

type CodeFunctionQualifierKindDto string

const (
	CodeFunctionQualifierKindDtoAlias   CodeFunctionQualifierKindDto = "Alias"
	CodeFunctionQualifierKindDtoVersion                              = "Version"
)

// @DataContract
type CodeFunctionQualifierDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Kind CodeFunctionQualifierKindDto `json:"kind,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	TargetVersion *string `json:"targetVersion,omitempty"`
}

// @DataContract
type CodeFunctionRunDto struct {
	// @DataMember
	FiredAt time.Time `json:"firedAt,omitempty"`
	// @DataMember
	Event string `json:"event"`
	// @DataMember
	Source string `json:"source"`
	// @DataMember
	Succeeded bool `json:"succeeded,omitempty"`
	// @DataMember
	StatusCode *int `json:"statusCode,omitempty"`
	// @DataMember
	DurationMs *int64 `json:"durationMs,omitempty"`
	// @DataMember
	Error *string `json:"error,omitempty"`
	// @DataMember
	RequestId *string `json:"requestId,omitempty"`
	// @DataMember
	Input *string `json:"input,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ExecutionIdentityName *string `json:"executionIdentityName,omitempty"`
	// @DataMember
	ExecutionIdentityIsDefault bool `json:"executionIdentityIsDefault,omitempty"`
	// @DataMember
	TriggerRunId *string `json:"triggerRunId,omitempty"`
}

// @DataContract
type WorkflowWaitSlotDto struct {
	/** @description As the author wrote it: a usr_ id, role:<name>, tag:<name>, role:<name>+tag:<name> or teamrole:<name>. Show this. */
	// @DataMember
	// @ApiMember(Description="As the author wrote it: a usr_ id, role:<name>, tag:<name>, role:<name>+tag:<name> or teamrole:<name>. Show this.")
	Label string `json:"label"`
	// @DataMember
	UserId *string `json:"userId,omitempty"`
	// @DataMember
	Role *string `json:"role,omitempty"`
	// @DataMember
	Tag *string `json:"tag,omitempty"`
	// @DataMember
	TeamRole *bool `json:"teamRole,omitempty"`
	/** @description Set when this slot is an AI agent's: the agent's id in the step. `userId` is then the agent's service user. */
	// @DataMember
	// @ApiMember(Description="Set when this slot is an AI agent's: the agent's id in the step. `userId` is then the agent's service user.")
	Agent *string `json:"agent,omitempty"`
	/** @description The reason given with the answer that filled this slot. An AI agent always gives one. */
	// @DataMember
	// @ApiMember(Description="The reason given with the answer that filled this slot. An AI agent always gives one.")
	Reason *string `json:"reason,omitempty"`
	// @DataMember
	AnsweredBy *string `json:"answeredBy,omitempty"`
	// @DataMember
	Decision *string `json:"decision,omitempty"`
	// @DataMember
	At *time.Time `json:"at,omitempty"`
	/** @description True = somebody who was not asked answered for this slot, using the override right. */
	// @DataMember
	// @ApiMember(Description="True = somebody who was not asked answered for this slot, using the override right.")
	Override *bool `json:"override,omitempty"`
}

// @DataContract
type WorkflowWaitAnswerDto struct {
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	Kind *string `json:"kind,omitempty"`
	// @DataMember
	Reason *string `json:"reason,omitempty"`
	// @DataMember
	Decision string `json:"decision"`
	/** @description Which slots this answer filled (places in `slots`, from 0). One person who matches two rules fills both with one answer. */
	// @DataMember
	// @ApiMember(Description="Which slots this answer filled (places in `slots`, from 0). One person who matches two rules fills both with one answer.")
	Slots []int `json:"slots,omitempty"`
	/** @description True = this person was not asked and answered on the override right. */
	// @DataMember
	// @ApiMember(Description="True = this person was not asked and answered on the override right.")
	Override *bool `json:"override,omitempty"`
	// @DataMember
	At time.Time `json:"at,omitempty"`
}

// @DataContract
type WorkflowWaitingOnDto struct {
	// @DataMember
	StepId string `json:"stepId"`
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	Until *time.Time `json:"until,omitempty"`
	// @DataMember
	Key *string `json:"key,omitempty"`
	/** @description The people told when the wait parked. An approval addressed to a role tells everybody who held that role then, so this list can be longer or shorter than `slots` — count `slots`, never this. */
	// @DataMember
	// @ApiMember(Description="The people told when the wait parked. An approval addressed to a role tells everybody who held that role then, so this list can be longer or shorter than `slots` — count `slots`, never this.")
	Assignees []string `json:"assignees,omitempty"`
	/** @description A group approval: how many of `slots` must approve. Absent = the first answer decides. */
	// @DataMember
	// @ApiMember(Description="A group approval: how many of `slots` must approve. Absent = the first answer decides.")
	Require *int `json:"require,omitempty"`
	/** @description One entry per thing the approval asks for: a person or a rule, and whether it is filled. The unit `require`, `approvals` and `rejections` count. */
	// @DataMember
	// @ApiMember(Description="One entry per thing the approval asks for: a person or a rule, and whether it is filled. The unit `require`, `approvals` and `rejections` count.")
	Slots []WorkflowWaitSlotDto `json:"slots,omitempty"`
	// @DataMember
	Answers []WorkflowWaitAnswerDto `json:"answers,omitempty"`
	/** @description Inbox rows only: true = this approval is yours; false = none of it is yours, so answering it is an override, if you hold the right. Absent = nobody is asked for a slot here, or it was not worked out. */
	// @DataMember
	// @ApiMember(Description="Inbox rows only: true = this approval is yours; false = none of it is yours, so answering it is an override, if you hold the right. Absent = nobody is asked for a slot here, or it was not worked out.")
	Mine *bool `json:"mine,omitempty"`
	// @DataMember
	ChildRunId *string `json:"childRunId,omitempty"`
}

// @DataContract
type WorkflowRunStepDto struct {
	// @DataMember
	StepId string `json:"stepId"`
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	Name *string `json:"name,omitempty"`
	// @DataMember
	ForeachStepId *string `json:"foreachStepId,omitempty"`
	// @DataMember
	ItemIndex *int `json:"itemIndex,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	Attempt int `json:"attempt,omitempty"`
	// @DataMember
	Pass int `json:"pass,omitempty"`
	// @DataMember
	StartedAt *time.Time `json:"startedAt,omitempty"`
	// @DataMember
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	// @DataMember
	DurationMs *int64 `json:"durationMs,omitempty"`
	// @DataMember
	Input *interface{} `json:"input,omitempty"`
	// @DataMember
	InputTruncated bool `json:"inputTruncated,omitempty"`
	// @DataMember
	Output *interface{} `json:"output,omitempty"`
	// @DataMember
	OutputTruncated bool `json:"outputTruncated,omitempty"`
	// @DataMember
	Error *WorkflowRunErrorDto `json:"error,omitempty"`
	// @DataMember
	ResumedBy *WorkflowRunActorDto `json:"resumedBy,omitempty"`
	// @DataMember
	Decision *string `json:"decision,omitempty"`
}

// @DataContract
type WorkflowRunDto struct {
	// @DataMember
	RunId string `json:"runId"`
	// @DataMember
	WorkflowId string `json:"workflowId"`
	// @DataMember
	Version *int `json:"version,omitempty"`
	// @DataMember
	IsDraft bool `json:"isDraft,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	Source string `json:"source"`
	// @DataMember
	StartedBy *WorkflowRunActorDto `json:"startedBy,omitempty"`
	// @DataMember
	TriggerId *string `json:"triggerId,omitempty"`
	// @DataMember
	TaskId *string `json:"taskId,omitempty"`
	// @DataMember
	ParentRunId *string `json:"parentRunId,omitempty"`
	// @DataMember
	Depth int `json:"depth,omitempty"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	CorrelationId *string `json:"correlationId,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ExecutionIdentityName *string `json:"executionIdentityName,omitempty"`
	// @DataMember
	ExecutionIdentityIsDefault bool `json:"executionIdentityIsDefault,omitempty"`
	// @DataMember
	StartedAt time.Time `json:"startedAt,omitempty"`
	// @DataMember
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	// @DataMember
	DurationMs *int64 `json:"durationMs,omitempty"`
	// @DataMember
	WaitingOn []WorkflowWaitingOnDto `json:"waitingOn"`
	// @DataMember
	Error *WorkflowRunErrorDto `json:"error,omitempty"`
	// @DataMember
	Output *interface{} `json:"output,omitempty"`
	// @DataMember
	StepRuns int `json:"stepRuns,omitempty"`
	// @DataMember
	Steps []WorkflowRunStepDto `json:"steps"`
	// @DataMember
	Request map[string]interface{} `json:"request,omitempty"`
	// @DataMember
	Trigger map[string]interface{} `json:"trigger,omitempty"`
}

// @DataContract
type WorkflowRunListProjection struct {
	// @DataMember
	RunId string `json:"runId"`
	// @DataMember
	WorkflowId string `json:"workflowId"`
	// @DataMember
	Version *int `json:"version,omitempty"`
	// @DataMember
	IsDraft bool `json:"isDraft,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	Source string `json:"source"`
	// @DataMember
	StartedAt time.Time `json:"startedAt,omitempty"`
	// @DataMember
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	// @DataMember
	DurationMs *int64 `json:"durationMs,omitempty"`
	// @DataMember
	StartedBy *WorkflowRunActorDto `json:"startedBy,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ExecutionIdentityName *string `json:"executionIdentityName,omitempty"`
	// @DataMember
	ExecutionIdentityIsDefault bool `json:"executionIdentityIsDefault,omitempty"`
	// @DataMember
	CurrentStepIds []string `json:"currentStepIds"`
	// @DataMember
	WaitingOn []WorkflowWaitingOnDto `json:"waitingOn"`
	// @DataMember
	Error *WorkflowRunErrorDto `json:"error,omitempty"`
}

// @DataContract
type TenantLogEntryDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Timestamp time.Time `json:"timestamp,omitempty"`
	// @DataMember
	Module string `json:"module"`
	// @DataMember
	Level string `json:"level"`
	// @DataMember
	EventCode string `json:"eventCode"`
	// @DataMember
	Title string `json:"title"`
	// @DataMember
	Message string `json:"message"`
	// @DataMember
	CorrelationId *string `json:"correlationId,omitempty"`
	// @DataMember
	TraceId *string `json:"traceId,omitempty"`
	// @DataMember
	SpanId *string `json:"spanId,omitempty"`
	// @DataMember
	Env string `json:"env"`
	// @DataMember
	Origin string `json:"origin"`
	// @DataMember
	Meta *IReadOnlyDictionary[string, string] `json:"meta,omitempty"`
}

// @DataContract
type PushTemplateListProjection struct {
	TemplateListProjection
	// @DataMember
	Languages []string `json:"languages"`
}

type PushSettings struct {
	MarketingTags     []TagDefinitionDto `json:"marketingTags,omitempty"`
	TransactionalTags []TagDefinitionDto `json:"transactionalTags,omitempty"`
}

type PushIntegrationListProjection struct {
	IntegrationListProjection
	// @DataMember
	Provider PushProvider `json:"provider,omitempty"`
}

// @DataContract
type PushDeviceListProjection struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	UserDisplayName *string `json:"userDisplayName,omitempty"`
	// @DataMember
	UserEmail *string `json:"userEmail,omitempty"`
	// @DataMember
	DeviceOs string `json:"deviceOs"`
	// @DataMember
	Token string `json:"token"`
	// @DataMember
	Brand *string `json:"brand,omitempty"`
	// @DataMember
	Manufacturer *string `json:"manufacturer,omitempty"`
	// @DataMember
	ModelName *string `json:"modelName,omitempty"`
	// @DataMember
	DeviceName *string `json:"deviceName,omitempty"`
	// @DataMember
	DeviceType *string `json:"deviceType,omitempty"`
	// @DataMember
	OsName *string `json:"osName,omitempty"`
	// @DataMember
	OsVersion *string `json:"osVersion,omitempty"`
	// @DataMember
	PlatformApiLevel *int `json:"platformApiLevel,omitempty"`
	// @DataMember
	Platform *string `json:"platform,omitempty"`
	// @DataMember
	AppVersion *string `json:"appVersion,omitempty"`
	// @DataMember
	InstallationId *string `json:"installationId,omitempty"`
	// @DataMember
	Locale *string `json:"locale,omitempty"`
	// @DataMember
	TimeZone *string `json:"timeZone,omitempty"`
	// @DataMember
	UpdatedAtUtc *time.Time `json:"updatedAtUtc,omitempty"`
}

// @DataContract
type TeamPushDeviceListProjection struct {
	PushDeviceListProjection
	// @DataMember
	OwnerKind string `json:"ownerKind"`
	// @DataMember
	OwnerName *string `json:"ownerName,omitempty"`
	// @DataMember
	OwnerEmail *string `json:"ownerEmail,omitempty"`
}

type InAppNotificationDto struct {
	Id           string     `json:"id"`
	ProjectId    string     `json:"projectId"`
	UserId       string     `json:"userId"`
	Channel      string     `json:"channel"`
	EventName    string     `json:"eventName"`
	PayloadJson  *string    `json:"payloadJson,omitempty"`
	IsRead       bool       `json:"isRead,omitempty"`
	SeenAtUtc    *time.Time `json:"seenAtUtc,omitempty"`
	ReadAtUtc    *time.Time `json:"readAtUtc,omitempty"`
	CreatedAtUtc time.Time  `json:"createdAtUtc,omitempty"`
}

type PaymentsWebhookLogEntry struct {
	RunId           *string   `json:"runId,omitempty"`
	IntegrationId   string    `json:"integrationId"`
	Source          string    `json:"source"`
	Env             *string   `json:"env,omitempty"`
	EventName       *string   `json:"eventName,omitempty"`
	ProviderEventId *string   `json:"providerEventId,omitempty"`
	StatusCode      int       `json:"statusCode,omitempty"`
	Description     string    `json:"description"`
	ReceivedOn      time.Time `json:"receivedOn,omitempty"`
}

type PaymentsWebhookRunOrderDto struct {
	OrderId *string `json:"orderId,omitempty"`
	Kind    string  `json:"kind"`
	From    *string `json:"from,omitempty"`
	To      *string `json:"to,omitempty"`
	Reason  string  `json:"reason"`
}

type PaymentsWebhookRunActionDto struct {
	TriggerId    string    `json:"triggerId"`
	TriggerName  *string   `json:"triggerName,omitempty"`
	Action       *string   `json:"action,omitempty"`
	Status       string    `json:"status"`
	Reason       *string   `json:"reason,omitempty"`
	Queue        *string   `json:"queue,omitempty"`
	MessageId    *string   `json:"messageId,omitempty"`
	Deliveries   *int      `json:"deliveries,omitempty"`
	NorbixEvent  string    `json:"norbixEvent"`
	At           time.Time `json:"at,omitempty"`
	TriggerRunId *string   `json:"triggerRunId,omitempty"`
}

type PaymentsWebhookRunDto struct {
	Id              string                        `json:"id"`
	CallId          string                        `json:"callId"`
	Env             string                        `json:"env"`
	IntegrationId   string                        `json:"integrationId"`
	Source          string                        `json:"source"`
	ReceivedOn      time.Time                     `json:"receivedOn,omitempty"`
	StatusCode      int                           `json:"statusCode,omitempty"`
	Outcome         string                        `json:"outcome"`
	Reason          string                        `json:"reason"`
	Description     string                        `json:"description"`
	EventName       *string                       `json:"eventName,omitempty"`
	ProviderEventId *string                       `json:"providerEventId,omitempty"`
	CorrelationId   *string                       `json:"correlationId,omitempty"`
	Fact            *PaymentEventDto              `json:"fact,omitempty"`
	Order           *PaymentsWebhookRunOrderDto   `json:"order,omitempty"`
	Actions         []PaymentsWebhookRunActionDto `json:"actions"`
	Part            int                           `json:"part,omitempty"`
	Parts           int                           `json:"parts,omitempty"`
}

type PaymentsWebhookRawCallDto struct {
	CallId       string            `json:"callId"`
	ReceivedOn   time.Time         `json:"receivedOn,omitempty"`
	ContentType  *string           `json:"contentType,omitempty"`
	Body         string            `json:"body"`
	Truncated    bool              `json:"truncated,omitempty"`
	MaskedFields int               `json:"maskedFields,omitempty"`
	Headers      map[string]string `json:"headers"`
	AnswerStatus int               `json:"answerStatus,omitempty"`
	AnswerBody   *string           `json:"answerBody,omitempty"`
	Parts        int               `json:"parts,omitempty"`
}

type PaymentsWebhookRunDetailsDto struct {
	Run PaymentsWebhookRunDto      `json:"run"`
	Raw *PaymentsWebhookRawCallDto `json:"raw,omitempty"`
}

// @DataContract
type PaymentTriggerProjectionList struct {
	TriggerProjectionList
	// @DataMember
	Type PaymentTriggerType `json:"type,omitempty"`
	// @DataMember
	Integrations []string `json:"integrations,omitempty"`
	// @DataMember
	Events []string `json:"events,omitempty"`
}

type PaymentsIntegrationListProjection struct {
	IntegrationListProjection
	// @DataMember
	GatewayPlatform PaymentGatewayPlatform `json:"gatewayPlatform,omitempty"`
}

type LoggingIntegrationListProjection struct {
	IntegrationListProjection
	// @DataMember
	Provider LoggingProvider `json:"provider,omitempty"`
	// @DataMember
	Env *string `json:"env,omitempty"`
}

type AgentOnboardingSnippet struct {
	Client      string `json:"client"`
	Config      string `json:"config"`
	Auth        string `json:"auth"`
	Kind        string `json:"kind"`
	Recommended bool   `json:"recommended,omitempty"`
}

type AiProjectContextCallerWireDto struct {
	Kind      string  `json:"kind"`
	Name      *string `json:"name,omitempty"`
	AccountId *string `json:"accountId,omitempty"`
}

type AiProjectContextIntegrationWireDto struct {
	Id        string   `json:"id"`
	Name      *string  `json:"name,omitempty"`
	Kind      *string  `json:"kind,omitempty"`
	Enabled   *bool    `json:"enabled,omitempty"`
	DefaultIn []string `json:"defaultIn"`
	Env       *string  `json:"env,omitempty"`
}

type AiProjectContextModuleWireDto struct {
	Name                 string                               `json:"name"`
	IntegrationsReadable *bool                                `json:"integrationsReadable,omitempty"`
	Integrations         []AiProjectContextIntegrationWireDto `json:"integrations,omitempty"`
}

type AiProjectContextProjectWireDto struct {
	Id                string                          `json:"id"`
	Name              string                          `json:"name"`
	UniqueName        *string                         `json:"uniqueName,omitempty"`
	Access            string                          `json:"access"`
	Description       *string                         `json:"description,omitempty"`
	DefaultLanguage   *string                         `json:"defaultLanguage,omitempty"`
	Languages         []string                        `json:"languages"`
	Environments      []string                        `json:"environments,omitempty"`
	PrimaryRegion     *string                         `json:"primaryRegion,omitempty"`
	AdditionalRegions []string                        `json:"additionalRegions,omitempty"`
	CorsOrigins       []string                        `json:"corsOrigins,omitempty"`
	ApiHost           *string                         `json:"apiHost,omitempty"`
	AdminUrl          *string                         `json:"adminUrl,omitempty"`
	MarketingUrl      *string                         `json:"marketingUrl,omitempty"`
	Modules           []AiProjectContextModuleWireDto `json:"modules,omitempty"`
}

type AiProjectContextWireDto struct {
	Version  string                           `json:"version"`
	Caller   AiProjectContextCallerWireDto    `json:"caller"`
	Projects []AiProjectContextProjectWireDto `json:"projects"`
	Hints    []string                         `json:"hints"`
}

type AiToolManifestParameter struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Required    bool    `json:"required,omitempty"`
	Description *string `json:"description,omitempty"`
}

type AiToolManifestItem struct {
	Name                 string                    `json:"name"`
	Description          string                    `json:"description"`
	Toolsets             []string                  `json:"toolsets"`
	RequiresConfirmation bool                      `json:"requiresConfirmation,omitempty"`
	Parameters           []AiToolManifestParameter `json:"parameters"`
}

type ScaffoldStep struct {
	Order       int        `json:"order,omitempty"`
	Kind        string     `json:"kind"`
	Title       string     `json:"title"`
	Tool        string     `json:"tool"`
	Arguments   JsonObject `json:"arguments"`
	CheckTool   *string    `json:"checkTool,omitempty"`
	TemplateRef *string    `json:"templateRef,omitempty"`
}

type ScaffoldIssue struct {
	Where   string `json:"where"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ScaffoldStepReportWithLink struct {
	Order        int                    `json:"order,omitempty"`
	Title        string                 `json:"title"`
	Tool         string                 `json:"tool"`
	Status       string                 `json:"status"`
	Id           *string                `json:"id,omitempty"`
	DashboardUrl *string                `json:"dashboardUrl,omitempty"`
	Note         *string                `json:"note,omitempty"`
	Errors       *IReadOnlyList[string] `json:"errors,omitempty"`
}

type ScaffoldApplyReport struct {
	Completed  bool                         `json:"completed,omitempty"`
	ProjectId  *string                      `json:"projectId,omitempty"`
	ProjectUrl *string                      `json:"projectUrl,omitempty"`
	Summary    *string                      `json:"summary,omitempty"`
	Steps      []ScaffoldStepReportWithLink `json:"steps"`
}

type TemplatePreviewPartResult struct {
	Name     string                `json:"name"`
	Rendered *string               `json:"rendered,omitempty"`
	Errors   IReadOnlyList[string] `json:"errors"`
}

type TemplatePreview struct {
	Channel string                                   `json:"channel"`
	Ok      bool                                     `json:"ok,omitempty"`
	Parts   IReadOnlyList[TemplatePreviewPartResult] `json:"parts"`
	Errors  IReadOnlyList[string]                    `json:"errors"`
}

type ProjectBriefSourceWireDto struct {
	Kind       string    `json:"kind"`
	SessionId  *string   `json:"sessionId,omitempty"`
	EntryId    *string   `json:"entryId,omitempty"`
	EntrySeq   *int64    `json:"entrySeq,omitempty"`
	EventId    *string   `json:"eventId,omitempty"`
	UserAuthId *string   `json:"userAuthId,omitempty"`
	AtUtc      time.Time `json:"atUtc,omitempty"`
	Surface    *string   `json:"surface,omitempty"`
	Quote      *string   `json:"quote,omitempty"`
	WorkItemId *string   `json:"workItemId,omitempty"`
}

type ProjectBriefSatisfiedByWireDto struct {
	ArtifactId string `json:"artifactId"`
	Tool       string `json:"tool"`
	Orphaned   bool   `json:"orphaned,omitempty"`
}

type ProjectBriefRequirementWireDto struct {
	Id           string                           `json:"id"`
	Text         string                           `json:"text"`
	Status       string                           `json:"status"`
	Confidence   float64                          `json:"confidence,omitempty"`
	IsAssumption bool                             `json:"isAssumption,omitempty"`
	Sources      []ProjectBriefSourceWireDto      `json:"sources"`
	SatisfiedBy  []ProjectBriefSatisfiedByWireDto `json:"satisfiedBy"`
	SinceEventId string                           `json:"sinceEventId"`
}

type ProjectBriefDecisionWireDto struct {
	EventId    string                      `json:"eventId"`
	Text       string                      `json:"text"`
	Confidence float64                     `json:"confidence,omitempty"`
	AtUtc      time.Time                   `json:"atUtc,omitempty"`
	Sources    []ProjectBriefSourceWireDto `json:"sources"`
}

type ProjectBriefAssumptionWireDto struct {
	RequirementId string    `json:"requirementId"`
	EventId       string    `json:"eventId"`
	Text          string    `json:"text"`
	Confidence    float64   `json:"confidence,omitempty"`
	AtUtc         time.Time `json:"atUtc,omitempty"`
}

type ProjectBriefSnapshotWireDto struct {
	ProjectId       string                           `json:"projectId"`
	UpToSeq         int64                            `json:"upToSeq,omitempty"`
	AtUtc           time.Time                        `json:"atUtc,omitempty"`
	Requirements    []ProjectBriefRequirementWireDto `json:"requirements"`
	Decisions       []ProjectBriefDecisionWireDto    `json:"decisions"`
	OpenAssumptions []ProjectBriefAssumptionWireDto  `json:"openAssumptions"`
	Summary         *string                          `json:"summary,omitempty"`
}

type ProjectBriefEventWireDto struct {
	Id                string                           `json:"id"`
	ProjectId         string                           `json:"projectId"`
	Seq               int64                            `json:"seq,omitempty"`
	AtUtc             time.Time                        `json:"atUtc,omitempty"`
	Kind              string                           `json:"kind"`
	RequirementId     *string                          `json:"requirementId,omitempty"`
	SupersedesEventId *string                          `json:"supersedesEventId,omitempty"`
	Text              string                           `json:"text"`
	Confidence        float64                          `json:"confidence,omitempty"`
	Sources           []ProjectBriefSourceWireDto      `json:"sources"`
	Origin            string                           `json:"origin"`
	SatisfiedBy       []ProjectBriefSatisfiedByWireDto `json:"satisfiedBy"`
}

type AppTemplateCollectionDto struct {
	Entity string `json:"entity"`
	Tier   string `json:"tier"`
}

type AppTemplateCardDto struct {
	Id          string                     `json:"id"`
	Name        string                     `json:"name"`
	Version     int                        `json:"version,omitempty"`
	Tags        []string                   `json:"tags"`
	Summary     string                     `json:"summary"`
	Collections []AppTemplateCollectionDto `json:"collections"`
	MatchedTags []string                   `json:"matchedTags"`
}

type AppTemplateCollectionSpecDto struct {
	FileName string `json:"fileName"`
	Json     string `json:"json"`
}

type SchemaTemplateCardDto struct {
	Id             string   `json:"id"`
	Title          string   `json:"title"`
	Summary        string   `json:"summary"`
	Aliases        []string `json:"aliases"`
	Tags           []string `json:"tags"`
	UsesBlocks     []string `json:"usesBlocks"`
	UsesTaxonomies []string `json:"usesTaxonomies"`
	Related        []string `json:"related"`
	MatchedOn      []string `json:"matchedOn"`
}

type EntityGraphEntityDto struct {
	Id         string   `json:"id"`
	Related    []string `json:"related"`
	IfDocument string   `json:"ifDocument"`
}

type AiTriggerType string

const (
	AiTriggerTypeOnCreditsWarning   AiTriggerType = "OnCreditsWarning"
	AiTriggerTypeOnCreditsExhausted               = "OnCreditsExhausted"
	AiTriggerTypeOnQuotaWarning                   = "OnQuotaWarning"
	AiTriggerTypeOnQuotaExhausted                 = "OnQuotaExhausted"
)

// @DataContract
type AiTriggerProjectionList struct {
	TriggerProjectionList
	// @DataMember
	Type AiTriggerType `json:"type,omitempty"`
}

// @DataContract
type AiTriggerDto struct {
	TriggerDto
	// @DataMember
	When AiTriggerType `json:"when,omitempty"`
}

type EmbeddingIntegrationDto struct {
	IntegrationDto
	Provider     EmbeddingProvider `json:"provider,omitempty"`
	Model        string            `json:"model"`
	Dimension    int               `json:"dimension,omitempty"`
	BaseUrl      *string           `json:"baseUrl,omitempty"`
	IsConfigured bool              `json:"isConfigured,omitempty"`
}

type EmbeddingIntegrationListProjection struct {
	IntegrationListProjection
	EmbeddingProvider EmbeddingProvider `json:"embeddingProvider,omitempty"`
	Model             string            `json:"model"`
	Dimension         int               `json:"dimension,omitempty"`
	IsConfigured      bool              `json:"isConfigured,omitempty"`
}

type LlmIntegrationListProjection struct {
	IntegrationListProjection
	LlmProvider  LlmProvider         `json:"llmProvider,omitempty"`
	BaseUrl      *string             `json:"baseUrl,omitempty"`
	DefaultModel *string             `json:"defaultModel,omitempty"`
	IsDefault    bool                `json:"isDefault,omitempty"`
	Models       []LlmModelOptionDto `json:"models"`
}

// @DataContract
type LlmModelSuggestionDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Provider LlmProvider `json:"provider,omitempty"`
	// @DataMember
	Vendor string `json:"vendor"`
	// @DataMember
	ModelId string `json:"modelId"`
	// @DataMember
	DisplayName string `json:"displayName"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Tags []string `json:"tags"`
	// @DataMember
	ContextWindow *int `json:"contextWindow,omitempty"`
	// @DataMember
	Order int `json:"order,omitempty"`
	// @DataMember
	ModelsPageUrl *string `json:"modelsPageUrl,omitempty"`
	// @DataMember
	CheckedOn string `json:"checkedOn"`
}

type McpIntegrationListProjection struct {
	IntegrationListProjection
	McpProvider McpProvider  `json:"mcpProvider,omitempty"`
	Transport   McpTransport `json:"transport,omitempty"`
	Category    *string      `json:"category,omitempty"`
	Description *string      `json:"description,omitempty"`
	Icon        *string      `json:"icon,omitempty"`
}

type IVirtualDirectory struct {
}

type IVirtualPathProvider struct {
	RootDirectory        *IVirtualDirectory `json:"rootDirectory,omitempty"`
	VirtualPathSeparator *string            `json:"virtualPathSeparator,omitempty"`
	RealPathSeparator    *string            `json:"realPathSeparator,omitempty"`
}

type IVirtualFile struct {
	VirtualPathProvider *IVirtualPathProvider `json:"virtualPathProvider,omitempty"`
	Extension           *string               `json:"extension,omitempty"`
	Length              int64                 `json:"length,omitempty"`
}

// @Flags()
type CacheControl int

const (
	CacheControlNone            CacheControl = 0
	CacheControlPublic          CacheControl = 1
	CacheControlPrivate         CacheControl = 2
	CacheControlMustRevalidate  CacheControl = 4
	CacheControlNoCache         CacheControl = 8
	CacheControlNoStore         CacheControl = 16
	CacheControlNoTransform     CacheControl = 32
	CacheControlProxyRevalidate CacheControl = 64
)

type IContentTypeWriter struct {
}

// @Flags()
type RequestAttributes int

const (
	RequestAttributesNone                  RequestAttributes = 0
	RequestAttributesLocalhost             RequestAttributes = 1
	RequestAttributesLocalSubnet           RequestAttributes = 2
	RequestAttributesExternal              RequestAttributes = 4
	RequestAttributesSecure                RequestAttributes = 8
	RequestAttributesInSecure              RequestAttributes = 16
	RequestAttributesAnySecurityMode       RequestAttributes = 24
	RequestAttributesHttpHead              RequestAttributes = 32
	RequestAttributesHttpGet               RequestAttributes = 64
	RequestAttributesHttpPost              RequestAttributes = 128
	RequestAttributesHttpPut               RequestAttributes = 256
	RequestAttributesHttpDelete            RequestAttributes = 512
	RequestAttributesHttpPatch             RequestAttributes = 1024
	RequestAttributesHttpOptions           RequestAttributes = 2048
	RequestAttributesHttpOther             RequestAttributes = 4096
	RequestAttributesAnyHttpMethod         RequestAttributes = 8160
	RequestAttributesOneWay                RequestAttributes = 8192
	RequestAttributesReply                 RequestAttributes = 16384
	RequestAttributesAnyCallStyle          RequestAttributes = 24576
	RequestAttributesSoap11                RequestAttributes = 32768
	RequestAttributesSoap12                RequestAttributes = 65536
	RequestAttributesXml                   RequestAttributes = 131072
	RequestAttributesJson                  RequestAttributes = 262144
	RequestAttributesJsv                   RequestAttributes = 524288
	RequestAttributesProtoBuf              RequestAttributes = 1048576
	RequestAttributesCsv                   RequestAttributes = 2097152
	RequestAttributesHtml                  RequestAttributes = 4194304
	RequestAttributesJsonl                 RequestAttributes = 8388608
	RequestAttributesMsgPack               RequestAttributes = 16777216
	RequestAttributesFormatOther           RequestAttributes = 33554432
	RequestAttributesAnyFormat             RequestAttributes = 67076096
	RequestAttributesHttp                  RequestAttributes = 67108864
	RequestAttributesMessageQueue          RequestAttributes = 134217728
	RequestAttributesTcp                   RequestAttributes = 268435456
	RequestAttributesGrpc                  RequestAttributes = 536870912
	RequestAttributesEndpointOther         RequestAttributes = 1073741824
	RequestAttributesAnyEndpoint           RequestAttributes = 2080374784
	RequestAttributesInProcess             RequestAttributes = -2147483648
	RequestAttributesInternalNetworkAccess RequestAttributes = -2147483645
	RequestAttributesAnyNetworkAccessType  RequestAttributes = -2147483641
	RequestAttributesAny                   RequestAttributes = -1
)

type IRequestPreferences struct {
	AcceptsBrotli  bool `json:"acceptsBrotli,omitempty"`
	AcceptsDeflate bool `json:"acceptsDeflate,omitempty"`
	AcceptsGzip    bool `json:"acceptsGzip,omitempty"`
}

type IHttpFile struct {
	Name          *string `json:"name,omitempty"`
	FileName      *string `json:"fileName,omitempty"`
	ContentLength int64   `json:"contentLength,omitempty"`
	ContentType   *string `json:"contentType,omitempty"`
	InputStream   []byte  `json:"inputStream,omitempty"`
}

type IRequest struct {
	OriginalRequest                *interface{}           `json:"originalRequest,omitempty"`
	Response                       *IResponse             `json:"response,omitempty"`
	OperationName                  *string                `json:"operationName,omitempty"`
	Verb                           *string                `json:"verb,omitempty"`
	RequestAttributes              RequestAttributes      `json:"requestAttributes,omitempty"`
	RequestPreferences             *IRequestPreferences   `json:"requestPreferences,omitempty"`
	Dto                            *interface{}           `json:"dto,omitempty"`
	ContentType                    *string                `json:"contentType,omitempty"`
	IsLocal                        bool                   `json:"isLocal,omitempty"`
	UserAgent                      *string                `json:"userAgent,omitempty"`
	Cookies                        map[string]Cookie      `json:"cookies,omitempty"`
	ResponseContentType            *string                `json:"responseContentType,omitempty"`
	HasExplicitResponseContentType bool                   `json:"hasExplicitResponseContentType,omitempty"`
	Items                          map[string]interface{} `json:"items,omitempty"`
	Headers                        *NameValueCollection   `json:"headers,omitempty"`
	QueryString                    *NameValueCollection   `json:"queryString,omitempty"`
	FormData                       *NameValueCollection   `json:"formData,omitempty"`
	UseBufferedStream              bool                   `json:"useBufferedStream,omitempty"`
	RawUrl                         *string                `json:"rawUrl,omitempty"`
	AbsoluteUri                    *string                `json:"absoluteUri,omitempty"`
	UserHostAddress                *string                `json:"userHostAddress,omitempty"`
	RemoteIp                       *string                `json:"remoteIp,omitempty"`
	Authorization                  *string                `json:"authorization,omitempty"`
	IsSecureConnection             bool                   `json:"isSecureConnection,omitempty"`
	AcceptTypes                    []string               `json:"acceptTypes,omitempty"`
	PathInfo                       *string                `json:"pathInfo,omitempty"`
	OriginalPathInfo               *string                `json:"originalPathInfo,omitempty"`
	InputStream                    []byte                 `json:"inputStream,omitempty"`
	ContentLength                  int64                  `json:"contentLength,omitempty"`
	Files                          []IHttpFile            `json:"files,omitempty"`
	UrlReferrer                    *string                `json:"urlReferrer,omitempty"`
	RequestAborted                 CancellationToken      `json:"requestAborted,omitempty"`
}

type IResponse struct {
	OriginalResponse  *interface{}           `json:"originalResponse,omitempty"`
	Request           *IRequest              `json:"request,omitempty"`
	StatusCode        int                    `json:"statusCode,omitempty"`
	StatusDescription *string                `json:"statusDescription,omitempty"`
	ContentType       *string                `json:"contentType,omitempty"`
	OutputStream      []byte                 `json:"outputStream,omitempty"`
	Dto               *interface{}           `json:"dto,omitempty"`
	UseBufferedStream bool                   `json:"useBufferedStream,omitempty"`
	IsClosed          bool                   `json:"isClosed,omitempty"`
	KeepAlive         bool                   `json:"keepAlive,omitempty"`
	HasStarted        bool                   `json:"hasStarted,omitempty"`
	Items             map[string]interface{} `json:"items,omitempty"`
}

// @DataContract
type SchedulerTaskListProjection struct {
	// @DataMember
	TaskId string `json:"taskId"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Cron string `json:"cron"`
	// @DataMember
	Type SchedulerTaskType `json:"type,omitempty"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	IsFailing bool `json:"isFailing,omitempty"`
	// @DataMember
	LastFailureReason *string `json:"lastFailureReason,omitempty"`
	// @DataMember
	LastFailedAtUnix *int64 `json:"lastFailedAtUnix,omitempty"`
	// @DataMember
	EndsAtUnix *int64 `json:"endsAtUnix,omitempty"`
	// @DataMember
	HasEnded bool `json:"hasEnded,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ViewId string `json:"viewId"`
}

type SchedulerTaskRunOutcome string

const (
	SchedulerTaskRunOutcomeFired   SchedulerTaskRunOutcome = "Fired"
	SchedulerTaskRunOutcomeFailed                          = "Failed"
	SchedulerTaskRunOutcomeSkipped                         = "Skipped"
)

// @DataContract
type SchedulerTaskRunDto struct {
	// @DataMember
	LogId string `json:"logId"`
	// @DataMember
	AtUtc time.Time `json:"atUtc,omitempty"`
	// @DataMember
	AtUnix int64 `json:"atUnix,omitempty"`
	// @DataMember
	Outcome SchedulerTaskRunOutcome `json:"outcome,omitempty"`
	// @DataMember
	Reason *string `json:"reason,omitempty"`
	// @DataMember
	Detail *string `json:"detail,omitempty"`
	// @DataMember
	CorrelationId *string `json:"correlationId,omitempty"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	ExecutionIdentityName *string `json:"executionIdentityName,omitempty"`
	// @DataMember
	ExecutionIdentityIsDefault bool `json:"executionIdentityIsDefault,omitempty"`
}

type ResolvedRefStatus string

const (
	ResolvedRefStatusOk           ResolvedRefStatus = "ok"
	ResolvedRefStatusNotFound                       = "notFound"
	ResolvedRefStatusUnauthorized                   = "unauthorized"
	ResolvedRefStatusSourceError                    = "sourceError"
	ResolvedRefStatusErased                         = "erased"
)

type ResolvedResourceEntry struct {
	Ref        interface{}       `json:"ref"`
	Status     ResolvedRefStatus `json:"status,omitempty"`
	Resolved   *interface{}      `json:"resolved,omitempty"`
	Diagnostic *string           `json:"diagnostic,omitempty"`
}

// @DataContract
type UserAiPlanDto struct {
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	PlanId *string `json:"planId,omitempty"`
	// @DataMember
	PlanName *string `json:"planName,omitempty"`
	// @DataMember
	Reason string `json:"reason"`
	// @DataMember
	RoleId *string `json:"roleId,omitempty"`
}

// @DataContract
type ChannelSubscriptionStateDto struct {
	// @DataMember
	Unsubscribed bool `json:"unsubscribed,omitempty"`
	// @DataMember
	BlockedTags map[string][]string `json:"blockedTags"`
	// @DataMember
	BounceState string `json:"bounceState"`
	// @DataMember
	LastBounceAt *time.Time `json:"lastBounceAt,omitempty"`
	// @DataMember
	SpamComplaint bool `json:"spamComplaint,omitempty"`
}

// @DataContract
type UserDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	ProjectId string `json:"projectId"`
	// @DataMember
	PrimaryEmail *string `json:"primaryEmail,omitempty"`
	// @DataMember
	PrimaryPhone *string `json:"primaryPhone,omitempty"`
	// @DataMember
	DisplayName *string `json:"displayName,omitempty"`
	// @DataMember
	FirstName *string `json:"firstName,omitempty"`
	// @DataMember
	LastName *string `json:"lastName,omitempty"`
	// @DataMember
	FullName *string `json:"fullName,omitempty"`
	// @DataMember
	Company *string `json:"company,omitempty"`
	// @DataMember
	Locale *string `json:"locale,omitempty"`
	// @DataMember
	TimeZone *string `json:"timeZone,omitempty"`
	// @DataMember
	Gender *string `json:"gender,omitempty"`
	// @DataMember
	BirthDate *int64 `json:"birthDate,omitempty"`
	// @DataMember
	AddressLine1 *string `json:"addressLine1,omitempty"`
	// @DataMember
	AddressLine2 *string `json:"addressLine2,omitempty"`
	// @DataMember
	Country *string `json:"country,omitempty"`
	// @DataMember
	City *string `json:"city,omitempty"`
	// @DataMember
	State *string `json:"state,omitempty"`
	// @DataMember
	PostalCode *string `json:"postalCode,omitempty"`
	// @DataMember
	Tags []string `json:"tags,omitempty"`
	// @DataMember
	Roles []string `json:"roles,omitempty"`
	// @DataMember
	Lifecycle string `json:"lifecycle"`
	// @DataMember
	SourceOfCreation string `json:"sourceOfCreation"`
	// @DataMember
	MergedIntoContactId *string `json:"mergedIntoContactId,omitempty"`
	// @DataMember
	CreatedOn time.Time `json:"createdOn,omitempty"`
	// @DataMember
	ModifiedOn time.Time `json:"modifiedOn,omitempty"`
	// @DataMember
	Auths []AuthDto `json:"auths,omitempty"`
	// @DataMember
	MarketingPreferences map[string]ChannelSubscriptionStateDto `json:"marketingPreferences,omitempty"`
}

// @DataContract
type ContactRolesRepairDto struct {
	// @DataMember(Name="dryRun")
	DryRun bool `json:"dryRun,omitempty"`
	// @DataMember(Name="contactsWithoutRoles")
	ContactsWithoutRoles int `json:"contactsWithoutRoles,omitempty"`
	// @DataMember(Name="contactsToRepair")
	ContactsToRepair int `json:"contactsToRepair,omitempty"`
	// @DataMember(Name="contactsRepaired")
	ContactsRepaired int `json:"contactsRepaired,omitempty"`
	// @DataMember(Name="contactsWithoutLoginRoleIds")
	ContactsWithoutLoginRoleIds int `json:"contactsWithoutLoginRoleIds,omitempty"`
	// @DataMember(Name="legacyRoleNamesIgnored")
	LegacyRoleNamesIgnored int `json:"legacyRoleNamesIgnored,omitempty"`
}

// @DataContract
type PublicFolderDto struct {
	// @DataMember(Order=1)
	Path string `json:"path"`
	// @DataMember(Order=2)
	PublicId string `json:"publicId"`
	// @DataMember(Order=3)
	PublicUrl *string `json:"publicUrl,omitempty"`
	// @DataMember(Order=4)
	Inherited bool `json:"inherited,omitempty"`
}

// @DataContract
type SchemaRefDto struct {
	// @DataMember(Order=1)
	SchemaId string `json:"schemaId"`
	// @DataMember(Order=2)
	SchemaName string `json:"schemaName"`
	// @DataMember(Order=3)
	DatabaseIntegrationId string `json:"databaseIntegrationId"`
}

type CollectionImportDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Schema SchemaRefDto `json:"schema"`
	// @DataMember
	File FileResourceRefDto `json:"file"`
	// @DataMember
	ErrorFile *FileResourceRefDto `json:"errorFile,omitempty"`
	// @DataMember
	Delimiter string `json:"delimiter"`
	// @DataMember
	HasHeader bool `json:"hasHeader,omitempty"`
	// @DataMember
	Status string `json:"status"`
	// @DataMember
	TotalRows int64 `json:"totalRows,omitempty"`
	// @DataMember
	TotalImported int64 `json:"totalImported,omitempty"`
	// @DataMember
	TotalErrors int64 `json:"totalErrors,omitempty"`
	// @DataMember
	FailureReason *string `json:"failureReason,omitempty"`
	// @DataMember
	Mapping []ImportColumnMappingDto `json:"mapping,omitempty"`
	// @DataMember
	CreatedOn time.Time `json:"createdOn,omitempty"`
	// @DataMember
	StartedOn *time.Time `json:"startedOn,omitempty"`
	// @DataMember
	CompletedOn *time.Time `json:"completedOn,omitempty"`
}

type ImportUploadTargetDto struct {
	// @DataMember
	Url string `json:"url"`
	// @DataMember
	ContentType string `json:"contentType"`
	// @DataMember
	File FileResourceRefDto `json:"file"`
}

type ImportFileColumnDto struct {
	// @DataMember
	Index int `json:"index,omitempty"`
	// @DataMember
	Header string `json:"header"`
	// @DataMember
	Samples []string `json:"samples"`
	// @DataMember
	DetectedType string `json:"detectedType"`
}

type ImportFileAnalysisDto struct {
	// @DataMember
	File FileResourceRefDto `json:"file"`
	// @DataMember
	Columns []ImportFileColumnDto `json:"columns"`
	// @DataMember
	SampleRowCount int `json:"sampleRowCount,omitempty"`
}

type CampaignStatus string

const (
	CampaignStatusPending    CampaignStatus = "Pending"
	CampaignStatusRegistered                = "Registered"
	CampaignStatusScheduled                 = "Scheduled"
	CampaignStatusStarted                   = "Started"
	CampaignStatusStopped                   = "Stopped"
	CampaignStatusProcessing                = "Processing"
	CampaignStatusCompleted                 = "Completed"
	CampaignStatusFailed                    = "Failed"
)

type CampaignStatusChangeEntryDto struct {
	Time   time.Time      `json:"time,omitempty"`
	Status CampaignStatus `json:"status,omitempty"`
	Errors []ErrorDto     `json:"errors,omitempty"`
}

// @DataContract
type CampaignOutcomeDto struct {
	// @DataMember
	Sent int `json:"sent,omitempty"`
	// @DataMember
	Failed int `json:"failed,omitempty"`
	// @DataMember
	Blocked int `json:"blocked,omitempty"`
	// @DataMember
	Cancelled int `json:"cancelled,omitempty"`
	// @DataMember
	RemovedRecipients int `json:"removedRecipients,omitempty"`
	// @DataMember
	BlockedReason *string `json:"blockedReason,omitempty"`
}

// @DataContract
type CampaignDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	CreatedOn time.Time `json:"createdOn,omitempty"`
	// @DataMember
	Language string `json:"language"`
	// @DataMember
	ForceCampaignLanguage bool `json:"forceCampaignLanguage,omitempty"`
	// @DataMember
	CampaignProcessingIntegrationId *string `json:"campaignProcessingIntegrationId,omitempty"`
	// @DataMember
	StatusHistory []CampaignStatusChangeEntryDto `json:"statusHistory"`
	// @DataMember
	Status *CampaignStatusChangeEntryDto `json:"status,omitempty"`
	// @DataMember
	TokenMappingValues []TokenMappingDto `json:"tokenMappingValues,omitempty"`
	// @DataMember
	Notes *string `json:"notes,omitempty"`
	// @DataMember
	CreatedById *string `json:"createdById,omitempty"`
	// @DataMember
	TimeZoneId *string `json:"timeZoneId,omitempty"`
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	TriggerId *string `json:"triggerId,omitempty"`
	// @DataMember
	TriggerType *TriggerType `json:"triggerType,omitempty"`
	// @DataMember
	Outcome *CampaignOutcomeDto `json:"outcome,omitempty"`
	// @DataMember
	Id *string `json:"id,omitempty"`
}

// @DataContract
type EmailCampaignDto struct {
	CampaignDto
	// @DataMember
	DeliverySettings EmailCampaignDeliverySettingsDto `json:"deliverySettings"`
	// @DataMember
	Template EmailTemplateDto `json:"template"`
	// @DataMember
	ValidationIntegrationId *string `json:"validationIntegrationId,omitempty"`
	// @DataMember
	AttachmentFileIds []string `json:"attachmentFileIds,omitempty"`
	// @DataMember
	TestOfIntegrationId *string `json:"testOfIntegrationId,omitempty"`
	// @DataMember
	TemplateIsSystem bool `json:"templateIsSystem,omitempty"`
}

// @DataContract
type EmailCampaignListProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	TemplateName string `json:"templateName"`
	// @DataMember
	TemplateId string `json:"templateId"`
	// @DataMember
	IntegrationId *string `json:"integrationId,omitempty"`
	// @DataMember
	Language string `json:"language"`
	// @DataMember
	Strategy string `json:"strategy"`
	// @DataMember
	LatestStatus *CampaignStatus `json:"latestStatus,omitempty"`
	// @DataMember
	CreatedOn time.Time `json:"createdOn,omitempty"`
	// @DataMember
	Outcome *CampaignOutcomeDto `json:"outcome,omitempty"`
	// @DataMember
	TestOfIntegrationId *string `json:"testOfIntegrationId,omitempty"`
}

type CampaignBatchStatus string

const (
	CampaignBatchStatusRegistered CampaignBatchStatus = "Registered"
	CampaignBatchStatusProcessing                     = "Processing"
	CampaignBatchStatusCompleted                      = "Completed"
	CampaignBatchStatusFailed                         = "Failed"
)

type BatchStatusChangeEntryDto struct {
	Time   time.Time           `json:"time,omitempty"`
	Status CampaignBatchStatus `json:"status,omitempty"`
	Errors []ErrorDto          `json:"errors,omitempty"`
}

// @DataContract
type CampaignBatchDto struct {
	// @DataMember
	CampaignId string `json:"campaignId"`
	// @DataMember
	BatchId string `json:"batchId"`
	// @DataMember
	StartAfter *string `json:"startAfter,omitempty"`
	// @DataMember
	StatusHistory []BatchStatusChangeEntryDto `json:"statusHistory"`
	// @DataMember
	Id string `json:"id"`
}

// @DataContract
type EmailRecipientDto struct {
	// @DataMember
	EmailAddress string `json:"emailAddress"`
	// @DataMember
	Language *string `json:"language,omitempty"`
	// @DataMember
	TimeZoneId *string `json:"timeZoneId,omitempty"`
	// @DataMember
	UserTokenMappings []TokenMappingDto `json:"userTokenMappings,omitempty"`
}

// @DataContract
type EmailRecipientsDto struct {
	// @DataMember
	To []EmailRecipientDto `json:"to,omitempty"`
	// @DataMember
	Cc []EmailRecipientDto `json:"cc,omitempty"`
	// @DataMember
	Bcc []EmailRecipientDto `json:"bcc,omitempty"`
	// @DataMember
	StartingAfter *string `json:"startingAfter,omitempty"`
	// @DataMember
	HasMore bool `json:"hasMore,omitempty"`
}

// @DataContract
type EmailCampaignBatchDto struct {
	CampaignBatchDto
	// @DataMember
	Recipients *EmailRecipientsDto `json:"recipients,omitempty"`
}

type CampaignNotificationStatus string

const (
	CampaignNotificationStatusCompleted                         CampaignNotificationStatus = "Completed"
	CampaignNotificationStatusBlockedByUserPreferenceBlockAll                              = "BlockedByUserPreferenceBlockAll"
	CampaignNotificationStatusBlockedByUserPreferenceBlockByTag                            = "BlockedByUserPreferenceBlockByTag"
	CampaignNotificationStatusFailed                                                       = "Failed"
	CampaignNotificationStatusViewed                                                       = "Viewed"
	CampaignNotificationStatusClicked                                                      = "Clicked"
	CampaignNotificationStatusBlockedByValidation                                          = "BlockedByValidation"
)

type NotificationStatusChangeEntryDto struct {
	Time       time.Time                  `json:"time,omitempty"`
	Status     CampaignNotificationStatus `json:"status,omitempty"`
	SourceId   *string                    `json:"sourceId,omitempty"`
	Errors     []ErrorDto                 `json:"errors,omitempty"`
	Tags       []string                   `json:"tags,omitempty"`
	Flag       *string                    `json:"flag,omitempty"`
	FlagReason *string                    `json:"flagReason,omitempty"`
}

type NotificationDeliveryState string

const (
	NotificationDeliveryStatePending   NotificationDeliveryState = "Pending"
	NotificationDeliveryStateSending                             = "Sending"
	NotificationDeliveryStateRetrying                            = "Retrying"
	NotificationDeliveryStateAccepted                            = "Accepted"
	NotificationDeliveryStateFailed                              = "Failed"
	NotificationDeliveryStateBlocked                             = "Blocked"
	NotificationDeliveryStateCancelled                           = "Cancelled"
)

type NotificationAttemptOutcome string

const (
	NotificationAttemptOutcomeAccepted NotificationAttemptOutcome = "Accepted"
	NotificationAttemptOutcomeFailed                              = "Failed"
	NotificationAttemptOutcomeBlocked                             = "Blocked"
)

type SendErrorCategory string

const (
	SendErrorCategoryUnknown   SendErrorCategory = "Unknown"
	SendErrorCategoryTransient                   = "Transient"
	SendErrorCategoryPermanent                   = "Permanent"
	SendErrorCategoryAmbiguous                   = "Ambiguous"
)

type NotificationAttemptTrigger string

const (
	NotificationAttemptTriggerInitial     NotificationAttemptTrigger = "Initial"
	NotificationAttemptTriggerAutoRetry                              = "AutoRetry"
	NotificationAttemptTriggerManualRetry                            = "ManualRetry"
)

// @DataContract
type NotificationAttemptDto struct {
	// @DataMember
	AttemptId string `json:"attemptId"`
	// @DataMember
	Number int `json:"number,omitempty"`
	// @DataMember
	StartedAt time.Time `json:"startedAt,omitempty"`
	// @DataMember
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	// @DataMember
	Outcome NotificationAttemptOutcome `json:"outcome,omitempty"`
	// @DataMember
	Category *SendErrorCategory `json:"category,omitempty"`
	// @DataMember
	StatusCode *int `json:"statusCode,omitempty"`
	// @DataMember
	ErrorCode *string `json:"errorCode,omitempty"`
	// @DataMember
	Message *string `json:"message,omitempty"`
	// @DataMember
	ProviderRef *string `json:"providerRef,omitempty"`
	// @DataMember
	RetryAfterSeconds *int `json:"retryAfterSeconds,omitempty"`
	// @DataMember
	Exhausted *bool `json:"exhausted,omitempty"`
	// @DataMember
	NextRetryAt *time.Time `json:"nextRetryAt,omitempty"`
	// @DataMember
	CorrelationId *string `json:"correlationId,omitempty"`
	// @DataMember
	Trigger NotificationAttemptTrigger `json:"trigger,omitempty"`
	// @DataMember
	RetryRequestId *string `json:"retryRequestId,omitempty"`
}

type DeliveryEventOutcome string

const (
	DeliveryEventOutcomeDelivered  DeliveryEventOutcome = "Delivered"
	DeliveryEventOutcomeBounced                         = "Bounced"
	DeliveryEventOutcomeComplained                      = "Complained"
	DeliveryEventOutcomeRejected                        = "Rejected"
	DeliveryEventOutcomeDeferred                        = "Deferred"
)

// @DataContract
type NotificationDeliveryEventDto struct {
	// @DataMember
	EventId *string `json:"eventId,omitempty"`
	// @DataMember
	Outcome DeliveryEventOutcome `json:"outcome,omitempty"`
	// @DataMember
	At time.Time `json:"at,omitempty"`
	// @DataMember
	Provider string `json:"provider"`
	// @DataMember
	ProviderRef *string `json:"providerRef,omitempty"`
	// @DataMember
	Reason *string `json:"reason,omitempty"`
}

// @DataContract
type CampaignBatchNotificationDto struct {
	// @DataMember
	CampaignId string `json:"campaignId"`
	// @DataMember
	BatchId string `json:"batchId"`
	// @DataMember
	NotificationId string `json:"notificationId"`
	// @DataMember
	RefNotificationId *string `json:"refNotificationId,omitempty"`
	// @DataMember
	Body *string `json:"body,omitempty"`
	// @DataMember
	Model map[string]string `json:"model,omitempty"`
	// @DataMember
	StatusHistory []NotificationStatusChangeEntryDto `json:"statusHistory"`
	// @DataMember
	State *NotificationDeliveryState `json:"state,omitempty"`
	// @DataMember
	StateChangedAt *time.Time `json:"stateChangedAt,omitempty"`
	// @DataMember
	Attempts []NotificationAttemptDto `json:"attempts,omitempty"`
	// @DataMember
	DeliveryEvents []NotificationDeliveryEventDto `json:"deliveryEvents,omitempty"`
	// @DataMember
	DeliveryOutcome *DeliveryEventOutcome `json:"deliveryOutcome,omitempty"`
	// @DataMember
	DeliveryOutcomeRank *int `json:"deliveryOutcomeRank,omitempty"`
	// @DataMember
	Id string `json:"id"`
}

type EmailRecipientField string

const (
	EmailRecipientFieldNotSet EmailRecipientField = "NotSet"
	EmailRecipientFieldTo                         = "To"
	EmailRecipientFieldCc                         = "Cc"
	EmailRecipientFieldBcc                        = "Bcc"
)

type RecipientRemovalReason string

const (
	RecipientRemovalReasonNotSet        RecipientRemovalReason = "NotSet"
	RecipientRemovalReasonOptedOut                             = "OptedOut"
	RecipientRemovalReasonCompliance                           = "Compliance"
	RecipientRemovalReasonUndeliverable                        = "Undeliverable"
)

// @DataContract
type RemovedRecipientDto struct {
	// @DataMember
	Address string `json:"address"`
	// @DataMember
	Field EmailRecipientField `json:"field,omitempty"`
	// @DataMember
	Reason RecipientRemovalReason `json:"reason,omitempty"`
	// @DataMember
	Tag *string `json:"tag,omitempty"`
}

// @DataContract
type SentAttachmentDto struct {
	// @DataMember
	FileName string `json:"fileName"`
	// @DataMember
	SizeBytes int64 `json:"sizeBytes,omitempty"`
	// @DataMember
	ContentType string `json:"contentType"`
}

// @DataContract
type EmailCampaignBatchNotificationDto struct {
	CampaignBatchNotificationDto
	// @DataMember
	Subject *string `json:"subject,omitempty"`
	// @DataMember
	Recipients EmailRecipientsDto `json:"recipients"`
	// @DataMember
	RemovedRecipients []RemovedRecipientDto `json:"removedRecipients,omitempty"`
	// @DataMember
	Content *EmailMessageContentDto `json:"content,omitempty"`
	// @DataMember
	Attachments []SentAttachmentDto `json:"attachments,omitempty"`
	// @DataMember
	TransactionalKind *string `json:"transactionalKind,omitempty"`
}

// @DataContract
type CampaignStatsDto struct {
	// @DataMember
	Batches int `json:"batches,omitempty"`
	// @DataMember
	Sent int `json:"sent,omitempty"`
	// @DataMember
	Failed int `json:"failed,omitempty"`
	// @DataMember
	FailedRetryable int `json:"failedRetryable,omitempty"`
	// @DataMember
	Cancelled int `json:"cancelled,omitempty"`
	// @DataMember
	Blocked int `json:"blocked,omitempty"`
	// @DataMember
	InProgress int `json:"inProgress,omitempty"`
	// @DataMember
	RemovedRecipients int `json:"removedRecipients,omitempty"`
	// @DataMember
	Delivered int `json:"delivered,omitempty"`
	// @DataMember
	Bounced int `json:"bounced,omitempty"`
	// @DataMember
	Complained int `json:"complained,omitempty"`
	// @DataMember
	Rejected int `json:"rejected,omitempty"`
	// @DataMember
	SuccessRate float64 `json:"successRate,omitempty"`
}

// @DataContract
type SmsCampaignDto struct {
	CampaignDto
	// @DataMember
	Recipients SmsCampaignDeliverySettingsDto `json:"recipients"`
	// @DataMember
	Template SmsTemplateDto `json:"template"`
}

// @DataContract
type SmsRecipientDto struct {
	// @DataMember
	PhoneNumber string `json:"phoneNumber"`
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	Language *string `json:"language,omitempty"`
	// @DataMember
	UserTokenMappings []TokenMappingDto `json:"userTokenMappings,omitempty"`
	// @DataMember
	TimeZoneId *string `json:"timeZoneId,omitempty"`
	// @DataMember
	Record *string `json:"record,omitempty"`
}

// @DataContract
type SmsRecipientsDto struct {
	// @DataMember
	To []SmsRecipientDto `json:"to,omitempty"`
	// @DataMember
	StartingAfter *string `json:"startingAfter,omitempty"`
	// @DataMember
	HasMore bool `json:"hasMore,omitempty"`
}

// @DataContract
type SmsCampaignBatchDto struct {
	CampaignBatchDto
	// @DataMember
	Recipients SmsRecipientsDto `json:"recipients"`
}

// @DataContract
type SmsCampaignBatchNotificationDto struct {
	CampaignBatchNotificationDto
	// @DataMember
	Recipients SmsRecipientsDto `json:"recipients"`
	// @DataMember
	Content *SmsMessageContentDto `json:"content,omitempty"`
}

// @DataContract
type PushAudienceCountDto struct {
	// @DataMember
	Devices int `json:"devices,omitempty"`
	// @DataMember
	Recipients int `json:"recipients,omitempty"`
	// @DataMember
	SkippedUserIds int `json:"skippedUserIds,omitempty"`
	// @DataMember
	IsCapped bool `json:"isCapped,omitempty"`
}

// @DataContract
type PushCampaignDto struct {
	CampaignDto
	// @DataMember
	Recipients PushCampaignDeliverySettingsDto `json:"recipients"`
	// @DataMember
	Template PushTemplateDto `json:"template"`
}

// @DataContract
type PushRecipientDto struct {
	// @DataMember
	DeviceTokens []PushDeviceDeliveryTokenDto `json:"deviceTokens"`
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	Language *string `json:"language,omitempty"`
	// @DataMember
	UserTokenMappings []TokenMappingDto `json:"userTokenMappings,omitempty"`
	// @DataMember
	TimeZoneId *string `json:"timeZoneId,omitempty"`
	// @DataMember
	Record *string `json:"record,omitempty"`
}

// @DataContract
type PushRecipientsDto struct {
	// @DataMember
	To []PushRecipientDto `json:"to,omitempty"`
	// @DataMember
	StartingAfter *string `json:"startingAfter,omitempty"`
	// @DataMember
	HasMore bool `json:"hasMore,omitempty"`
}

// @DataContract
type PushCampaignBatchDto struct {
	CampaignBatchDto
	// @DataMember
	Recipients PushRecipientsDto `json:"recipients"`
}

// @DataContract
type NotificationReadMarkDto struct {
	// @DataMember
	UserId string `json:"userId"`
	// @DataMember
	ReadAtUtc time.Time `json:"readAtUtc,omitempty"`
}

// @DataContract
type PushCampaignBatchNotificationDto struct {
	CampaignBatchNotificationDto
	// @DataMember
	Subject *string `json:"subject,omitempty"`
	// @DataMember
	Recipients PushRecipientsDto `json:"recipients"`
	// @DataMember
	Content *PushMessageContentDto `json:"content,omitempty"`
	// @DataMember
	ReadBy []NotificationReadMarkDto `json:"readBy,omitempty"`
}

type ConsentPurposeDto struct {
	Key             string   `json:"key"`
	Name            string   `json:"name"`
	Channel         string   `json:"channel"`
	MappedTags      []string `json:"mappedTags"`
	RegulatoryBasis []string `json:"regulatoryBasis"`
	Description     *string  `json:"description,omitempty"`
	IsDeprecated    bool     `json:"isDeprecated,omitempty"`
}

type RetentionWindowDto struct {
	DataKind string `json:"dataKind"`
	Days     int    `json:"days,omitempty"`
	Action   string `json:"action"`
}

type ProjectComplianceDto struct {
	Regimes          []string             `json:"regimes"`
	ConsentPurposes  []ConsentPurposeDto  `json:"consentPurposes"`
	RetentionWindows []RetentionWindowDto `json:"retentionWindows"`
}

type LegalHoldDto struct {
	Id          string     `json:"id"`
	SubjectKind string     `json:"subjectKind"`
	SubjectId   string     `json:"subjectId"`
	Reason      string     `json:"reason"`
	PlacedAt    time.Time  `json:"placedAt,omitempty"`
	PlacedBy    *string    `json:"placedBy,omitempty"`
	ReleasedAt  *time.Time `json:"releasedAt,omitempty"`
	ReleasedBy  *string    `json:"releasedBy,omitempty"`
}

type DsarRequestDto struct {
	Id              string     `json:"id"`
	SubjectKind     string     `json:"subjectKind"`
	SubjectId       string     `json:"subjectId"`
	Status          string     `json:"status"`
	ReceivedAt      time.Time  `json:"receivedAt,omitempty"`
	SlaDeadline     time.Time  `json:"slaDeadline,omitempty"`
	AutoApproveAt   *time.Time `json:"autoApproveAt,omitempty"`
	DecidedAt       *time.Time `json:"decidedAt,omitempty"`
	DecidedBy       *string    `json:"decidedBy,omitempty"`
	RejectionReason *string    `json:"rejectionReason,omitempty"`
}

type ComplianceAuditEntryDto struct {
	Id          string            `json:"id"`
	Timestamp   time.Time         `json:"timestamp,omitempty"`
	Action      string            `json:"action"`
	SubjectKind *string           `json:"subjectKind,omitempty"`
	SubjectId   *string           `json:"subjectId,omitempty"`
	Reason      *string           `json:"reason,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type AccountComplianceDto struct {
	DsarMode              string  `json:"dsarMode"`
	DsarDelayDays         int     `json:"dsarDelayDays,omitempty"`
	AutoForwardAdvisories bool    `json:"autoForwardAdvisories,omitempty"`
	SecurityContact       *string `json:"securityContact,omitempty"`
}

type SupportCaseKind string

const (
	SupportCaseKindQuestion       SupportCaseKind = "Question"
	SupportCaseKindBug                            = "Bug"
	SupportCaseKindIncident                       = "Incident"
	SupportCaseKindBilling                        = "Billing"
	SupportCaseKindSecurity                       = "Security"
	SupportCaseKindFeatureRequest                 = "FeatureRequest"
)

type SupportCaseSeverity string

const (
	SupportCaseSeverityS1 SupportCaseSeverity = "S1"
	SupportCaseSeverityS2                     = "S2"
	SupportCaseSeverityS3                     = "S3"
	SupportCaseSeverityS4                     = "S4"
)

type SupportCaseStatus string

const (
	SupportCaseStatusOpen              SupportCaseStatus = "Open"
	SupportCaseStatusTriaged                             = "Triaged"
	SupportCaseStatusInProgress                          = "InProgress"
	SupportCaseStatusWaitingOnCustomer                   = "WaitingOnCustomer"
	SupportCaseStatusResolved                            = "Resolved"
	SupportCaseStatusClosed                              = "Closed"
)

type SupportCustomerStatus string

const (
	SupportCustomerStatusPending SupportCustomerStatus = "Pending"
	SupportCustomerStatusOpen                          = "Open"
	SupportCustomerStatusSolved                        = "Solved"
	SupportCustomerStatusClosed                        = "Closed"
)

type DeploymentMode string

const (
	DeploymentModeManaged    DeploymentMode = "Managed"
	DeploymentModeSelfHosted                = "SelfHosted"
	DeploymentModeEnterprise                = "Enterprise"
)

type SupportCaseSource string

const (
	SupportCaseSourceCloud SupportCaseSource = "Cloud"
	SupportCaseSourceApi                     = "Api"
	SupportCaseSourceCli                     = "Cli"
	SupportCaseSourceSdk                     = "Sdk"
	SupportCaseSourceMcp                     = "Mcp"
)

// @DataContract
type SupportCaseDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	AccountId string `json:"accountId"`
	// @DataMember
	ProjectId *string `json:"projectId,omitempty"`
	// @DataMember
	ReporterId *string `json:"reporterId,omitempty"`
	// @DataMember
	Kind SupportCaseKind `json:"kind,omitempty"`
	// @DataMember
	Severity SupportCaseSeverity `json:"severity,omitempty"`
	// @DataMember
	Status SupportCaseStatus `json:"status,omitempty"`
	// @DataMember
	CustomerStatus SupportCustomerStatus `json:"customerStatus,omitempty"`
	// @DataMember
	Subject string `json:"subject"`
	// @DataMember
	AffectedModule *string `json:"affectedModule,omitempty"`
	// @DataMember
	DeploymentMode DeploymentMode `json:"deploymentMode,omitempty"`
	// @DataMember
	GatewayVersion *string `json:"gatewayVersion,omitempty"`
	// @DataMember
	Region *string `json:"region,omitempty"`
	// @DataMember
	PlanTier *string `json:"planTier,omitempty"`
	// @DataMember
	OpenedOn int64 `json:"openedOn,omitempty"`
	// @DataMember
	FirstResponseOn *int64 `json:"firstResponseOn,omitempty"`
	// @DataMember
	ResolvedOn *int64 `json:"resolvedOn,omitempty"`
	// @DataMember
	ClosedOn *int64 `json:"closedOn,omitempty"`
	// @DataMember
	Resolution *string `json:"resolution,omitempty"`
	// @DataMember
	AssigneeId *string `json:"assigneeId,omitempty"`
	// @DataMember
	AssigneeName *string `json:"assigneeName,omitempty"`
	// @DataMember
	Source *SupportCaseSource `json:"source,omitempty"`
	// @DataMember
	Automatic bool `json:"automatic,omitempty"`
	// @DataMember
	ReportedBy *string `json:"reportedBy,omitempty"`
	// @DataMember
	MessageCount int `json:"messageCount,omitempty"`
	// @DataMember
	CountedMessageIds []string `json:"countedMessageIds,omitempty"`
	// @DataMember
	LastMessageOn *int64 `json:"lastMessageOn,omitempty"`
	// @DataMember
	AttachmentCount int `json:"attachmentCount,omitempty"`
	// @DataMember
	AttachmentIds []string `json:"attachmentIds,omitempty"`
	// @DataMember
	RemovedAttachmentIds []string `json:"removedAttachmentIds,omitempty"`
}

type SupportMessageAuthorKind string

const (
	SupportMessageAuthorKindCustomer SupportMessageAuthorKind = "Customer"
	SupportMessageAuthorKindStaff                             = "Staff"
	SupportMessageAuthorKindAi                                = "Ai"
	SupportMessageAuthorKindSystem                            = "System"
)

// @DataContract
type SupportCaseMessageDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	CaseId string `json:"caseId"`
	// @DataMember
	AuthorKind SupportMessageAuthorKind `json:"authorKind,omitempty"`
	// @DataMember
	AuthorId *string `json:"authorId,omitempty"`
	// @DataMember
	AuthorDisplayName *string `json:"authorDisplayName,omitempty"`
	// @DataMember
	Body string `json:"body"`
	// @DataMember
	SentOn int64 `json:"sentOn,omitempty"`
	// @DataMember
	Evidence map[string]string `json:"evidence,omitempty"`
}

// @DataContract
type SupportCaseAttachmentDto struct {
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	CaseId string `json:"caseId"`
	// @DataMember
	FileName string `json:"fileName"`
	// @DataMember
	SizeBytes int64 `json:"sizeBytes,omitempty"`
	// @DataMember
	ContentType string `json:"contentType"`
	// @DataMember
	AddedByKind SupportMessageAuthorKind `json:"addedByKind,omitempty"`
	// @DataMember
	AddedById *string `json:"addedById,omitempty"`
	// @DataMember
	AddedOn int64 `json:"addedOn,omitempty"`
	// @DataMember
	AddedByYou bool `json:"addedByYou,omitempty"`
	// @DataMember
	CanDelete bool `json:"canDelete,omitempty"`
}

// @DataContract
type SupportCaseDetailDto struct {
	// @DataMember
	Case SupportCaseDto `json:"case"`
	// @DataMember
	Messages []SupportCaseMessageDto `json:"messages"`
	// @DataMember
	Attachments []SupportCaseAttachmentDto `json:"attachments"`
}

// @DataContract
type SupportCaseListProjection struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	ProjectId *string `json:"projectId,omitempty"`
	// @DataMember
	Kind SupportCaseKind `json:"kind,omitempty"`
	// @DataMember
	Severity SupportCaseSeverity `json:"severity,omitempty"`
	// @DataMember
	Status SupportCaseStatus `json:"status,omitempty"`
	// @DataMember
	CustomerStatus SupportCustomerStatus `json:"customerStatus,omitempty"`
	// @DataMember
	Subject string `json:"subject"`
	// @DataMember
	OpenedOn int64 `json:"openedOn,omitempty"`
	// @DataMember
	MessageCount int `json:"messageCount,omitempty"`
	// @DataMember
	LastMessageOn *int64 `json:"lastMessageOn,omitempty"`
	// @DataMember
	Source *SupportCaseSource `json:"source,omitempty"`
	// @DataMember
	Automatic bool `json:"automatic,omitempty"`
	// @DataMember
	AttachmentCount int `json:"attachmentCount,omitempty"`
}

// @DataContract
type DiagnosticPackStepDescriptorDto struct {
	// @DataMember
	StepId string `json:"stepId"`
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	Description string `json:"description"`
	// @DataMember
	Parameters map[string]string `json:"parameters"`
}

// @DataContract
type DiagnosticPackDescriptorDto struct {
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Version int `json:"version,omitempty"`
	// @DataMember
	Summary string `json:"summary"`
	// @DataMember
	Steps []DiagnosticPackStepDescriptorDto `json:"steps"`
}

// @DataContract
type DiagnosticPackStepResultDto struct {
	// @DataMember
	StepId string `json:"stepId"`
	// @DataMember
	Kind string `json:"kind"`
	// @DataMember
	IsSuccess bool `json:"isSuccess,omitempty"`
	// @DataMember
	Result *interface{} `json:"result,omitempty"`
	// @DataMember
	ErrorMessage *string `json:"errorMessage,omitempty"`
}

// @DataContract
type DiagnosticPackRunResultDto struct {
	// @DataMember
	PackName string `json:"packName"`
	// @DataMember
	PackVersion int `json:"packVersion,omitempty"`
	// @DataMember
	CaseId *string `json:"caseId,omitempty"`
	// @DataMember
	Steps []DiagnosticPackStepResultDto `json:"steps"`
}

// @DataContract
type DiagnosticEchoRegionDto struct {
}

// @DataContract
type DiagnosticEchoDto struct {
	// @DataMember
	ContainerName *string `json:"containerName,omitempty"`
	// @DataMember
	IsManagedService bool `json:"isManagedService,omitempty"`
	// @DataMember
	ApiVersion string `json:"apiVersion"`
	// @DataMember
	HubVersion string `json:"hubVersion"`
	// @DataMember
	Release string `json:"release"`
	// @DataMember
	Runtime string `json:"runtime"`
	// @DataMember
	HubUrl string `json:"hubUrl"`
	// @DataMember
	ApiUrl string `json:"apiUrl"`
	// @DataMember
	LicensePresent bool `json:"licensePresent,omitempty"`
	// @DataMember
	Regions []DiagnosticEchoRegionDto `json:"regions,omitempty"`
}

// @DataContract
type DiagnosticEventItemDto struct {
	// @DataMember
	Position int64 `json:"position,omitempty"`
	// @DataMember
	EventType string `json:"eventType"`
	// @DataMember
	Payload map[string]string `json:"payload,omitempty"`
}

// @DataContract
type DiagnosticEventsPageDto struct {
	// @DataMember
	Stream string `json:"stream"`
	// @DataMember
	From int64 `json:"from,omitempty"`
	// @DataMember
	Count int `json:"count,omitempty"`
	// @DataMember
	HasMore bool `json:"hasMore,omitempty"`
	// @DataMember
	NextFrom int64 `json:"nextFrom,omitempty"`
	// @DataMember
	Items []DiagnosticEventItemDto `json:"items"`
}

// @DataContract
type DiagnosticLogsResponse struct {
	// @DataMember
	List *PaginatedResponse[TenantLogEntryDto] `json:"list,omitempty"`
}

// @DataContract
type DiagnosticRedisListItemDto struct {
	// @DataMember
	ViewId string `json:"viewId"`
	// @DataMember
	Name *string `json:"name,omitempty"`
	// @DataMember
	Status *string `json:"status,omitempty"`
}

// @DataContract
type DiagnosticRedisInspectDto struct {
	// @DataMember
	KeyPattern string `json:"keyPattern"`
	// @DataMember
	CacheKey string `json:"cacheKey"`
	// @DataMember
	IsList bool `json:"isList,omitempty"`
	// @DataMember
	Item map[string]interface{} `json:"item,omitempty"`
	// @DataMember
	ListItems []DiagnosticRedisListItemDto `json:"listItems,omitempty"`
	// @DataMember
	HasMore bool `json:"hasMore,omitempty"`
	// @DataMember
	StartingAfter *string `json:"startingAfter,omitempty"`
}

// @DataContract
type DiagnosticHealthCheckDto struct {
	// @DataMember
	CheckId string `json:"checkId"`
	// @DataMember
	IsHealthy bool `json:"isHealthy,omitempty"`
	// @DataMember
	StatusCode int `json:"statusCode,omitempty"`
	// @DataMember
	Detail *string `json:"detail,omitempty"`
}

type EchoResponse struct {
	Release                     CodeMashRelease         `json:"release,omitempty"`
	Runtime                     CodeMashRuntime         `json:"runtime,omitempty"`
	ManagedServiceHubUrl        string                  `json:"managedServiceHubUrl"`
	ManagedServiceApiUrl        string                  `json:"managedServiceApiUrl"`
	HubUrl                      string                  `json:"hubUrl"`
	ApiUrl                      string                  `json:"apiUrl"`
	ApiVersion                  string                  `json:"apiVersion"`
	HubVersion                  string                  `json:"hubVersion"`
	ApiUrlTemplate              *string                 `json:"apiUrlTemplate,omitempty"`
	EmailServiceConfigured      bool                    `json:"emailServiceConfigured,omitempty"`
	RootBootstrapPasswordSource *string                 `json:"rootBootstrapPasswordSource,omitempty"`
	Regions                     []EchoRegionDto         `json:"regions,omitempty"`
	Agent                       *EchoAgentDto           `json:"agent,omitempty"`
	HostingPlatform             *EchoHostingPlatformDto `json:"hostingPlatform,omitempty"`
	Connect                     *EchoConnectDto         `json:"connect,omitempty"`
	Keyless                     *EchoKeylessDto         `json:"keyless,omitempty"`
}

type PublicProjectConfigDto struct {
	DisplayName string          `json:"displayName"`
	WebsiteUrl  *string         `json:"websiteUrl,omitempty"`
	Branding    *PublicBrandDto `json:"branding,omitempty"`
	Auth        PublicAuthDto   `json:"auth"`
	AiChat      PublicAiChatDto `json:"aiChat"`
}

type PublicLegalDocumentDto struct {
	Kind      string  `json:"kind"`
	Title     *string `json:"title,omitempty"`
	Body      string  `json:"body"`
	Available bool    `json:"available,omitempty"`
}

// @DataContract
type CheckTriggerExecutionIdentityResponse struct {
	ResponseBase
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	IsDefault bool `json:"isDefault,omitempty"`
	// @DataMember
	CanAssign bool `json:"canAssign,omitempty"`
	// @DataMember
	MissingPermissions []string `json:"missingPermissions"`
	// @DataMember
	CallerMissingPermissions []string `json:"callerMissingPermissions"`
	// @DataMember
	Refusals []ExecutionIdentityRefusalDto `json:"refusals"`
}

// @DataContract
type GetTriggerDefinitionResponse struct {
	ResponseBase
	// @DataMember
	Trigger *interface{} `json:"trigger,omitempty"`
}

// @DataContract
type GetTriggersNeedingAttentionResponse struct {
	ResponseBase
	// @DataMember
	Items []TriggerAttentionDto `json:"items"`
}

type GetTriggerRunsResponse struct {
	ResponseBase
	List *PaginatedResponse[TriggerRunListProjection] `json:"list,omitempty"`
}

type GetTriggerRunResponse struct {
	ResponseBase
	Item *TriggerRunDto `json:"item,omitempty"`
}

// @DataContract
type TestTriggerPreExecuteCodeResponse struct {
	ResponseBase
	// @DataMember
	Outcome string `json:"outcome"`
	// @DataMember
	TriggerRuns bool `json:"triggerRuns,omitempty"`
	// @DataMember
	Problems []TriggerActivationTestProblem `json:"problems"`
}

// @DataContract
type GetFlexClustersResponse struct {
	ResponseBase
	// @DataMember
	Clusters *IReadOnlyList[FlexClusterDto] `json:"clusters,omitempty"`
	// @DataMember
	CanCreateNew bool `json:"canCreateNew,omitempty"`
	// @DataMember
	CannotCreateReason *string `json:"cannotCreateReason,omitempty"`
}

type EmptyResponse struct {
	ResponseBase
}

type GetAccountProfileResponse struct {
	ResponseBase
	Item *AccountOwnerDto `json:"item,omitempty"`
}

type GetAccountStatusResponse struct {
	ResponseBase
	Item *AccountStatusDto `json:"item,omitempty"`
}

// @DataContract
type CheckBundleDiscountResponse struct {
	ResponseBase
	// @DataMember
	Discount *BundleDiscountDto `json:"discount,omitempty"`
}

// @DataContract
type CreateStripeCheckoutSessionResponse struct {
	IdResponse
	// @DataMember
	TrialIncluded bool `json:"trialIncluded,omitempty"`
	// @DataMember
	NoTrialReason *string `json:"noTrialReason,omitempty"`
	// @DataMember
	ClientSecret *string `json:"clientSecret,omitempty"`
	// @DataMember
	PublishableKey *string `json:"publishableKey,omitempty"`
}

// @DataContract
type GetStripeBillingPortalUrlResponse struct {
	IdResponse
}

// @DataContract
type GetManagedServiceBundlesResponse struct {
	ResponseBase
	// @DataMember
	Bundles *IReadOnlyList[ManagedServiceBundleDto] `json:"bundles,omitempty"`
}

// @DataContract
type CreateTeamMemberFromInvitationResponse struct {
	IdResponse
	// @DataMember
	Token *string `json:"token,omitempty"`
}

// @DataContract
type TrialWaitlistResponse struct {
	ResponseBase
	// @DataMember
	Status *string `json:"status,omitempty"`
	// @DataMember
	Message *string `json:"message,omitempty"`
}

// @DataContract
type TrialAvailabilityResponse struct {
	ResponseBase
	// @DataMember
	LimitsOn bool `json:"limitsOn,omitempty"`
	// @DataMember
	Region *string `json:"region,omitempty"`
	// @DataMember
	TrialsOpen bool `json:"trialsOpen,omitempty"`
	// @DataMember
	WaitlistOpen bool `json:"waitlistOpen,omitempty"`
	// @DataMember
	OnWaitlist bool `json:"onWaitlist,omitempty"`
	// @DataMember
	Refusal *string `json:"refusal,omitempty"`
}

type GetAccountUsageBillingResponse struct {
	ResponseBase
	Item *UsageBillingDto `json:"item,omitempty"`
}

type GetAccountCurrentMonthCostsResponse struct {
	ResponseBase
	Item *CurrentMonthCostsDto `json:"item,omitempty"`
}

type PromoteEnvironmentResponse struct {
	ResponseBase
	Item *PromotionResultDto `json:"item,omitempty"`
}

type RepairEnvironmentBuiltInsResponse struct {
	ResponseBase
	Items []BuiltInRepairDto `json:"items"`
}

type GetProjectEnvironmentsResponse struct {
	ResponseBase
	Item *ProjectEnvironmentsDto `json:"item,omitempty"`
}

type GetEnvironmentAdminUrlResponse struct {
	ResponseBase
	Item *EnvironmentAdminUrlDto `json:"item,omitempty"`
}

type GetProjectResponse struct {
	ResponseBase
	Item *ProjectDto `json:"item,omitempty"`
}

type GetProjectsResponse struct {
	ResponseBase
	List []ProjectListItemDto `json:"list,omitempty"`
}

type GetAccountRegionsResponse struct {
	ResponseBase
	Items []ProjectRegionDto `json:"items,omitempty"`
}

// @DataContract
type GetProjectHealthResponse struct {
	ResponseBase
	// @DataMember
	Item *ProjectHealthDto `json:"item,omitempty"`
}

type WaitForProjectActiveResponse struct {
	ResponseBase
	Status        *string `json:"status,omitempty"`
	IsActive      bool    `json:"isActive,omitempty"`
	WaitedSeconds int     `json:"waitedSeconds,omitempty"`
	Message       *string `json:"message,omitempty"`
}

type GetProjectTokensResponse struct {
	ResponseBase
	Tokens []TokenMappingDto `json:"tokens,omitempty"`
}

type AdminPortalStructureDto struct {
	ProjectId   string                 `json:"projectId"`
	DisplayName string                 `json:"displayName"`
	Modules     []AdminPortalModuleDto `json:"modules"`
}

type CreateAiCreditPackCheckoutResponse struct {
	ResponseBase
	Result *AiCreditPackCheckoutDto `json:"result,omitempty"`
}

type GetProjectAiPlansResponse struct {
	ResponseBase
	Result *ProjectAiPlansDto `json:"result,omitempty"`
}

type UpdateProjectAiPlansResponse struct {
	ResponseBase
	PlanIds []string `json:"planIds"`
}

type GetProjectAiSettingsResponse struct {
	ResponseBase
	Result *ProjectAiSettingsDto `json:"result,omitempty"`
}

type GetProjectAiUsageResponse struct {
	ResponseBase
	Result *ProjectAiUsageDto `json:"result,omitempty"`
}

// @DataContract
type CheckProjectLanguagesResponse struct {
	ResponseBase
	// @DataMember
	Templates []TemplateLanguageGapDto `json:"templates"`
}

// @DataContract
type CreateAccountResponse struct {
	IdResponse
	// @DataMember
	Token *string `json:"token,omitempty"`
	// @DataMember
	Auth *ss.AuthenticateResponse `json:"auth,omitempty"`
	// @DataMember
	Meta map[string]string `json:"meta,omitempty"`
}

type AccountTrustedDevicesResponse struct {
	ResponseBase
	Devices []AccountTrustedDeviceDto `json:"devices"`
}

type AccountTwoFactorResponse struct {
	ResponseBase
	SetupAvailable               bool       `json:"setupAvailable,omitempty"`
	AuthenticatorEnabled         bool       `json:"authenticatorEnabled,omitempty"`
	AuthenticatorEnabledAtUtc    *time.Time `json:"authenticatorEnabledAtUtc,omitempty"`
	TeamRequiresAuthenticatorApp bool       `json:"teamRequiresAuthenticatorApp,omitempty"`
}

type AccountAuthenticatorSetupResponse struct {
	ResponseBase
	Secret       *string    `json:"secret,omitempty"`
	SetupLink    *string    `json:"setupLink,omitempty"`
	ExpiresAtUtc *time.Time `json:"expiresAtUtc,omitempty"`
}

type AccountTeamTwoFactorResponse struct {
	ResponseBase
	RequireAuthenticatorApp bool                            `json:"requireAuthenticatorApp,omitempty"`
	SetupAvailable          bool                            `json:"setupAvailable,omitempty"`
	Members                 []AccountTeamTwoFactorMemberDto `json:"members"`
}

type GetAccountCollaboratorsResponse struct {
	ResponseBase
	List *PaginatedResponse[AuthDto] `json:"list,omitempty"`
}

type GetTeamMemberResponse struct {
	ResponseBase
	Item *TeamMemberDetailsDto `json:"item,omitempty"`
}

type GetAccountPasswordPolicyResponse struct {
	ResponseBase
	Policy *AccountPasswordPolicyDto `json:"policy,omitempty"`
}

type GetAccountTeamPoliciesResponse struct {
	ResponseBase
	Policies []PolicyItemDto `json:"policies,omitempty"`
}

type GetAccountTeamRolesResponse struct {
	ResponseBase
	Roles []AccountTeamRoleDto `json:"roles,omitempty"`
}

type GetAccountTeamInvitationsResponse struct {
	ResponseBase
	Items []TeamInvitationDto `json:"items"`
}

// @DataContract
type CreateDashboardApiTokenResponse struct {
	ResponseBase
	// @DataMember
	AccessToken *string `json:"accessToken,omitempty"`
	// @DataMember
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

type AccountPasskeyOkResponse struct {
	ResponseBase
}

type AccountPasskeyVerificationTokenResponse struct {
	ResponseBase
	VerificationToken string `json:"verificationToken"`
}

type AccountPasskeyCeremonyOptionsResponse struct {
	ResponseBase
	CeremonyId  string `json:"ceremonyId"`
	OptionsJson string `json:"optionsJson"`
}

type AccountPasskeyAuthTokensResponse struct {
	ResponseBase
	AccessToken      string   `json:"accessToken"`
	RefreshToken     string   `json:"refreshToken"`
	ExpiresInSeconds int      `json:"expiresInSeconds,omitempty"`
	RecoveryCodes    []string `json:"recoveryCodes,omitempty"`
}

type AccountPasskeyListResponse struct {
	ResponseBase
	Passkeys []AccountPasskeyListItemDto `json:"passkeys"`
}

type AccountPasskeyEnrollmentResponse struct {
	ResponseBase
	RecoveryCodes []string `json:"recoveryCodes,omitempty"`
}

// @DataContract
type OnboardingEmailsResponse struct {
	ResponseBase
	// @DataMember
	Stopped bool `json:"stopped,omitempty"`
}

type MyEmailPreferencesResponse struct {
	ResponseBase
	Item *AccountEmailPreferencesDto `json:"item,omitempty"`
}

type GetMyAccountUserProfileResponse struct {
	ResponseBase
	Item *AuthDto `json:"item,omitempty"`
}

// @DataContract
type CreateAiServiceUserResponse struct {
	ResponseBase
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	KeyId string `json:"keyId"`
	// @DataMember
	Key string `json:"key"`
}

// @DataContract
type ListAiServiceUsersResponse struct {
	ResponseBase
	// @DataMember
	Items []AiServiceUserDto `json:"items"`
}

// @DataContract
type RotateAiServiceUserKeyResponse struct {
	ResponseBase
	// @DataMember
	KeyId string `json:"keyId"`
	// @DataMember
	Key string `json:"key"`
}

type ImportUsersResponse struct {
	ResponseBase
	Result *UsersImportDto `json:"result,omitempty"`
}

type RepairLoginProjectIdsResponse struct {
	ResponseBase
	Result *LoginProjectRepairDto `json:"result,omitempty"`
}

type IssueServiceUserApiKeyResponse struct {
	Id             int                     `json:"id,omitempty"`
	Name           string                  `json:"name"`
	Key            string                  `json:"key"`
	Environment    *string                 `json:"environment,omitempty"`
	ResponseStatus *CodeMashResponseStatus `json:"responseStatus,omitempty"`
}

type ListServiceUserApiKeysResponse struct {
	Keys           []ServiceUserApiKeyDto  `json:"keys"`
	ResponseStatus *CodeMashResponseStatus `json:"responseStatus,omitempty"`
}

type GetMembershipTriggerResponse struct {
	GetTriggerResponse
	Trigger *MembershipTriggerDto `json:"trigger,omitempty"`
}

// @DataContract
type GetMembershipTriggersResponse struct {
	GetTriggersResponse
	// @DataMember
	List *PaginatedResponse[MembershipTriggerProjectionList] `json:"list,omitempty"`
}

type GetMembershipTriggerEventValuesResponse struct {
	ResponseBase
	Result *MembershipTriggerEventsDto `json:"result,omitempty"`
}

type GetRoleResponse struct {
	ResponseBase
	Role *RoleItemDto `json:"role,omitempty"`
}

type GetRolesResponse struct {
	ResponseBase
	Roles []RoleListProjectionDto `json:"roles"`
}

type GetPolicyResponse struct {
	ResponseBase
	Policy *PolicyItemDto `json:"policy,omitempty"`
}

type GetPoliciesResponse struct {
	ResponseBase
	Policies []PolicyItemDto `json:"policies"`
}

type GetPasskeySettingsResponse struct {
	ResponseBase
	Result *PasskeySettingsDto `json:"result,omitempty"`
}

type GetMembershipIntegrationResponse struct {
	ResponseBase
	Item *MembershipIntegrationDto `json:"item,omitempty"`
}

type GetMembershipIntegrationsResponse struct {
	ResponseBase
	List *PaginatedResponse[MembershipIntegrationListProjection] `json:"list,omitempty"`
}

type GetExecutionIdentitiesResponse struct {
	ResponseBase
	Identities []ExecutionIdentityDto `json:"identities"`
}

type GetAuthorizationSettingsResponse struct {
	ResponseBase
	Result *MembershipAuthorizationViewDto `json:"result,omitempty"`
}

type GetMembershipEmailBindingsResponse struct {
	ResponseBase
	Result *MembershipEmailBindingsDto `json:"result,omitempty"`
}

type UpdatePasswordComplexityResponse struct {
	ResponseBase
	Result bool `json:"result,omitempty"`
}

type GetAuthenticationSettingsResponse struct {
	ResponseBase
	Result *MembershipAuthenticationViewDto `json:"result,omitempty"`
}

type GetSchemaTriggerResponse struct {
	GetTriggerResponse
	Trigger *SchemaTriggerDto `json:"trigger,omitempty"`
}

type GetSchemaTriggersResponse struct {
	GetTriggersResponse
	List *PaginatedResponse[SchemaTriggerProjectionList] `json:"list,omitempty"`
}

type GetDatabaseTaxonomyResponse struct {
	ResponseBase
	Item *TaxonomyDto `json:"item,omitempty"`
}

type GetDatabaseTaxonomiesResponse struct {
	ResponseBase
	List *PaginatedResponse[TaxonomyListProjection] `json:"list,omitempty"`
}

type GetDatabaseTaxonomyTreeResponse struct {
	ResponseBase
	Tree []TaxonomyTreeDto `json:"tree,omitempty"`
}

type GetDatabaseTaxonomyTermResponse struct {
	ResponseBase
	Item *TermDto `json:"item,omitempty"`
}

type GetDatabaseMergedTermTreeResponse struct {
	ResponseBase
	Tree []TermTreeDto `json:"tree,omitempty"`
}

type GetDatabaseTaxonomyTermTreeResponse struct {
	ResponseBase
	Tree []TermTreeDto `json:"tree,omitempty"`
}

// @DataContract
type ApplyDatabaseSchemaBundleResponse struct {
	ResponseBase
	// @DataMember
	Tier *string `json:"tier,omitempty"`
	// @DataMember
	Taxonomies []AppliedTaxonomyDto `json:"taxonomies"`
	// @DataMember
	Collections []AppliedCollectionDto `json:"collections"`
	// @DataMember
	Decisions []string `json:"decisions"`
	// @DataMember
	Errors []string `json:"errors"`
}

type EndUserOwnRecordsReportResponse struct {
	ResponseBase
	Result *EndUserOwnRecordsReportDto `json:"result,omitempty"`
}

type GetDatabaseSchemaResponse struct {
	ResponseBase
	Item *SchemaDto `json:"item,omitempty"`
}

type GetDatabaseSchemasResponse struct {
	ResponseBase
	List *PaginatedResponse[SchemaListProjection] `json:"list,omitempty"`
}

type GetDatabaseSchemaDraftResponse struct {
	ResponseBase
	Item *SchemaDraftDto `json:"item,omitempty"`
}

type GetDatabaseSchemaIndexStatusResponse struct {
	ResponseBase
	Status *SchemaIndexStatusDto `json:"status,omitempty"`
}

type GetDatabaseSchemaListSettingsResponse struct {
	ResponseBase
	Settings *SchemaListSettingsDto `json:"settings,omitempty"`
}

type GetDatabaseSchemaVersionDiffResponse struct {
	ResponseBase
	Item *SchemaDiffDto `json:"item,omitempty"`
}

type GetDatabaseSchemaVersionsResponse struct {
	ResponseBase
	Items []SchemaVersionSummaryDto `json:"items,omitempty"`
}

type AggregateRecordsResponse struct {
	ResponseBase
	Result []interface{} `json:"result,omitempty"`
}

type CountRecordsResponse struct {
	ResponseBase
	Count int64 `json:"count,omitempty"`
}

type DistinctRecordValuesResponse struct {
	ResponseBase
	Values []interface{} `json:"values,omitempty"`
}

type ExecuteRecordsAggregateResponse struct {
	ResponseBase
	Result []interface{} `json:"result,omitempty"`
}

type FindRecordsResponse struct {
	ResponseBase
	List *PaginatedResponse[interface{}] `json:"list,omitempty"`
}

type FindOneRecordResponse struct {
	ResponseBase
	Result *interface{} `json:"result,omitempty"`
}

type GetCollectionIndexesResponse struct {
	ResponseBase
	Indexes []CollectionIndexDto `json:"indexes,omitempty"`
}

// @DataContract
type SeedCollectionRecordsResponse struct {
	ResponseBase
	// @DataMember
	Result *SeedCollectionRecordsResultDto `json:"result,omitempty"`
}

type GetDatabaseIntegrationResponse struct {
	ResponseBase
	Item *DatabaseIntegrationDto `json:"item,omitempty"`
}

type GetDatabaseIntegrationsResponse struct {
	ResponseBase
	DefaultIntegrationId *string                                               `json:"defaultIntegrationId,omitempty"`
	List                 *PaginatedResponse[DatabaseIntegrationListProjection] `json:"list,omitempty"`
}

type GetAllowedFlexTiersResponse struct {
	ResponseBase
	Tiers []FlexTierDto `json:"tiers,omitempty"`
}

type GetNetworkAddressesResponse struct {
	ResponseBase
	Regions []NetworkAddressesDto `json:"regions,omitempty"`
}

// @DataContract
type TestDatabaseIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
}

type GetDatabaseAggregateResponse struct {
	ResponseBase
	Item *MongoDbAggregateDto `json:"item,omitempty"`
}

type GetDatabaseAggregatesResponse struct {
	ResponseBase
	List *PaginatedResponse[MongoDbAggregateListProjection] `json:"list,omitempty"`
}

type TestDatabaseAggregateResponse struct {
	ResponseBase
	Result []interface{} `json:"result,omitempty"`
}

type GetFilesTriggerResponse struct {
	GetTriggerResponse
	Trigger *FilesTriggerDto `json:"trigger,omitempty"`
}

type GetFilesTriggersResponse struct {
	GetTriggersResponse
	List *PaginatedResponse[FilesTriggerProjectionList] `json:"list,omitempty"`
}

type GetFilesIntegrationResponse struct {
	ResponseBase
	Item *FilesIntegrationDto `json:"item,omitempty"`
}

type GetFilesIntegrationsResponse struct {
	ResponseBase
	DefaultIntegrationId *string                                            `json:"defaultIntegrationId,omitempty"`
	List                 *PaginatedResponse[FilesIntegrationListProjection] `json:"list,omitempty"`
	AvailableProviders   []FileProvider                                     `json:"availableProviders"`
}

type GetIntegrationSecretsResponse struct {
	ResponseBase
	Result []IntegrationSecretDto `json:"result"`
}

type GetKeylessIntegrationSetupResponse struct {
	ResponseBase
	IntegrationId     *string                           `json:"integrationId,omitempty"`
	Env               *string                           `json:"env,omitempty"`
	Module            *string                           `json:"module,omitempty"`
	Cloud             *string                           `json:"cloud,omitempty"`
	Issuer            *string                           `json:"issuer,omitempty"`
	Available         bool                              `json:"available,omitempty"`
	UnavailableReason *string                           `json:"unavailableReason,omitempty"`
	Subject           *string                           `json:"subject,omitempty"`
	Audience          *string                           `json:"audience,omitempty"`
	Script            *string                           `json:"script,omitempty"`
	Templates         []KeylessIntegrationSetupTemplate `json:"templates,omitempty"`
}

// @DataContract
type TestFilesIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
}

type GetFileCopiesResponse struct {
	ResponseBase
	Copies []FileCopyDto `json:"copies"`
}

type GetFileByIdResponse struct {
	ResponseBase
	File      *FileResourceRefDto `json:"file,omitempty"`
	IsPublic  *bool               `json:"isPublic,omitempty"`
	PublicUrl *string             `json:"publicUrl,omitempty"`
}

type GetNotificationModuleDisableDependenciesResponse struct {
	ResponseBase
	Dependencies *NotificationModuleDisableDependenciesDto `json:"dependencies,omitempty"`
}

// @DataContract
type TestEmailValidationIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items []TestEmailValidationItemDto `json:"items"`
}

type GetEmailTemplateResponse struct {
	ResponseBase
	Item *EmailTemplateDto `json:"item,omitempty"`
}

type GetEmailTemplatesResponse struct {
	ResponseBase
	List *PaginatedResponse[EmailTemplateListProjection] `json:"list,omitempty"`
}

type GetHtmlFromMjmlResponse struct {
	ResponseBase
	Variables            []string              `json:"variables,omitempty"`
	HtmlFromMjmlResponse *HtmlFromMjmlResponse `json:"htmlFromMjmlResponse,omitempty"`
}

type GetSystemEmailTemplateResponse struct {
	ResponseBase
	Item *SystemEmailTemplateDto `json:"item,omitempty"`
}

type GetSystemEmailTemplatesResponse struct {
	ResponseBase
	List *PaginatedResponse[SystemEmailTemplateListProjection] `json:"list,omitempty"`
}

type GetEmailTemplateAvailableTokensResponse struct {
	ResponseBase
	Tokens map[string][]string `json:"tokens,omitempty"`
}

type GetEmailSignatureResponse struct {
	ResponseBase
	Item *EmailSignatureDto `json:"item,omitempty"`
}

type GetEmailSignaturesResponse struct {
	ResponseBase
	List *PaginatedResponse[ListItemWithTranslationsProjection] `json:"list,omitempty"`
}

type GetEmailSettingsResponse struct {
	ResponseBase
	Settings   *EmailSettings       `json:"settings,omitempty"`
	SystemTags []GroupDefinitionDto `json:"systemTags,omitempty"`
}

// @DataContract
type CheckEmailIntegrationDomainHealthResponse struct {
	ResponseBase
	// @DataMember
	Domain *string `json:"domain,omitempty"`
	// @DataMember
	Items *IReadOnlyList[DomainHealthRecordItemDto] `json:"items,omitempty"`
}

type GetEmailIntegrationResponse struct {
	ResponseBase
	Item *EmailIntegrationDto `json:"item,omitempty"`
}

type GetEmailIntegrationsResponse struct {
	ResponseBase
	DefaultIntegrationId *string                                            `json:"defaultIntegrationId,omitempty"`
	List                 *PaginatedResponse[EmailIntegrationListProjection] `json:"list,omitempty"`
}

// @DataContract
type TestEmailIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
	// @DataMember
	CampaignId *string `json:"campaignId,omitempty"`
}

type GetEmailFooterResponse struct {
	ResponseBase
	Item *EmailFooterDto `json:"item,omitempty"`
}

type GetEmailFootersResponse struct {
	ResponseBase
	List *PaginatedResponse[ListItemWithTranslationsProjection] `json:"list,omitempty"`
}

type GetEmailPreferencesByLinkResponse struct {
	ResponseBase
	Item *EmailLinkPreferencesDto `json:"item,omitempty"`
}

// @DataContract
type RecordEmailClicksResponse struct {
	ResponseBase
	// @DataMember
	Recorded int `json:"recorded,omitempty"`
	// @DataMember
	Duplicates int `json:"duplicates,omitempty"`
	// @DataMember
	Flagged int `json:"flagged,omitempty"`
	// @DataMember
	Rejected int `json:"rejected,omitempty"`
	// @DataMember
	Clicks []EmailClickResultDto `json:"clicks,omitempty"`
}

type GetSmsTemplateResponse struct {
	ResponseBase
	Item *SmsTemplateDto `json:"item,omitempty"`
}

type GetSmsTemplatesResponse struct {
	ResponseBase
	List *PaginatedResponse[SmsTemplateListProjection] `json:"list,omitempty"`
}

type GetSmsMessageContentTokensResponse struct {
	ResponseBase
	Tokens map[string][]string `json:"tokens,omitempty"`
}

type RenderSmsTextResponse struct {
	ResponseBase
	Variables []string `json:"variables,omitempty"`
	Text      *string  `json:"text,omitempty"`
}

type GetSmsSettingsResponse struct {
	ResponseBase
	Settings *SmsSettings `json:"settings,omitempty"`
}

type GetSmsIntegrationResponse struct {
	ResponseBase
	Item *SmsIntegrationDto `json:"item,omitempty"`
}

type GetSmsIntegrationsResponse struct {
	ResponseBase
	DefaultIntegrationId *string                                          `json:"defaultIntegrationId,omitempty"`
	List                 *PaginatedResponse[SmsIntegrationListProjection] `json:"list,omitempty"`
}

// @DataContract
type TestSmsIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
}

// @DataContract
type WorkflowResponse struct {
	ResponseBase
	// @DataMember
	Workflow *WorkflowDto `json:"workflow,omitempty"`
}

// @DataContract
type WorkflowVersionsResponse struct {
	ResponseBase
	// @DataMember
	Items []WorkflowVersionSummaryDto `json:"items,omitempty"`
}

// @DataContract
type WorkflowVersionDiffResponse struct {
	ResponseBase
	// @DataMember
	Diff *WorkflowVersionDiffDto `json:"diff,omitempty"`
}

// @DataContract
type ValidateCodeWorkflowResponse struct {
	ResponseBase
	// @DataMember
	IsValid bool `json:"isValid,omitempty"`
	// @DataMember
	Errors []WorkflowValidationIssueDto `json:"errors"`
	// @DataMember
	Warnings []WorkflowValidationIssueDto `json:"warnings"`
	// @DataMember
	Ports *WorkflowPortsDto `json:"ports,omitempty"`
}

// @DataContract
type WorkflowsResponse struct {
	ResponseBase
	// @DataMember
	List *PaginatedResponse[WorkflowListProjection] `json:"list,omitempty"`
}

// @DataContract
type WorkflowSchemaResponse struct {
	ResponseBase
	// @DataMember
	Schema *WorkflowSchemaDto `json:"schema,omitempty"`
}

type GetMarketplaceListingResponse struct {
	ResponseBase
	Listing *MarketplaceListingDto `json:"listing,omitempty"`
}

type GetMarketplaceTokensResponse struct {
	ResponseBase
	Tokens []string `json:"tokens,omitempty"`
}

type GetMarketplaceListingsResponse struct {
	ResponseBase
	List *PaginatedResponse[MarketplaceListingProjection] `json:"list,omitempty"`
}

// @DataContract
type GetMarketplaceIntegrationAccessResponse struct {
	ResponseBase
	// @DataMember
	Roles IReadOnlyList[MarketplaceAccessRoleDto] `json:"roles"`
	// @DataMember
	Packages IReadOnlyList[MarketplaceAccessPackageDto] `json:"packages"`
	// @DataMember
	Tools IReadOnlyList[MarketplaceAccessToolDto] `json:"tools"`
	// @DataMember
	Functions IReadOnlyList[MarketplaceAccessFunctionDto] `json:"functions"`
	// @DataMember
	CanManage bool `json:"canManage,omitempty"`
}

// @DataContract
type SaveMarketplaceIntegrationCustomAccessResponse struct {
	ResponseBase
	// @DataMember
	PolicyId *string `json:"policyId,omitempty"`
	// @DataMember
	Created bool `json:"created,omitempty"`
	// @DataMember
	UsedByRoles int `json:"usedByRoles,omitempty"`
}

type GetMarketplaceIntegrationResponse struct {
	ResponseBase
	Integration *MarketplaceIntegrationDto `json:"integration,omitempty"`
}

type GetMarketplaceIntegrationsResponse struct {
	ResponseBase
	List *PaginatedResponse[MarketplaceIntegrationListProjection] `json:"list,omitempty"`
}

type GetMarketplaceIntegrationToolsResponse struct {
	ResponseBase
	Tools       IReadOnlyList[MarketplaceMcpToolDto] `json:"tools"`
	ListedAt    *time.Time                           `json:"listedAt,omitempty"`
	CatalogHash *string                              `json:"catalogHash,omitempty"`
	Truncated   bool                                 `json:"truncated,omitempty"`
}

type StartMarketplaceIntegrationSignInResponse struct {
	ResponseBase
	AuthorizeUrl *string    `json:"authorizeUrl,omitempty"`
	RedirectUrl  *string    `json:"redirectUrl,omitempty"`
	ExpiresAt    *time.Time `json:"expiresAt,omitempty"`
}

type SignOutMarketplaceIntegrationResponse struct {
	ResponseBase
	WasSignedIn bool    `json:"wasSignedIn,omitempty"`
	Revoke      *string `json:"revoke,omitempty"`
}

type EmptyMarketplaceSecretsResponse struct {
	ResponseBase
}

type RevealMarketplaceIntegrationSecretsResponse struct {
	ResponseBase
	Secrets *IReadOnlyDictionary[string, string] `json:"secrets,omitempty"`
}

// @DataContract
type TestMarketplaceIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
	// @DataMember
	Steps *IReadOnlyList[MarketplaceValidationStepResultDto] `json:"steps,omitempty"`
	// @DataMember
	AccessChanges *MarketplaceAccessChangesDto `json:"accessChanges,omitempty"`
}

type SetMarketplaceIntegrationTokenMappingsResponse struct {
	ResponseBase
}

type GetMarketplaceFunctionResponse struct {
	ResponseBase
	Function *MarketplaceFunctionDto `json:"function,omitempty"`
}

type GetMarketplaceFunctionsResponse struct {
	ResponseBase
	List *PaginatedResponse[MarketplaceFunctionProjection] `json:"list,omitempty"`
}

type GetMarketplaceFunctionCatalogResponse struct {
	ResponseBase
	Functions IReadOnlyList[MarketplaceFunctionDefinitionDto] `json:"functions"`
}

type GetMarketplaceFunctionRunsResponse struct {
	ResponseBase
	Runs []MarketplaceFunctionRunDto `json:"runs"`
}

type GetCodeIntegrationResponse struct {
	ResponseBase
	Item *CodeIntegrationDto `json:"item,omitempty"`
}

type GetCodeIntegrationsResponse struct {
	ResponseBase
	List *PaginatedResponse[CodeIntegrationListProjection] `json:"list,omitempty"`
}

// @DataContract
type TestCodeIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
}

type GetCodeFunctionsResponse struct {
	ResponseBase
	List *PaginatedResponse[CodeFunctionDescriptorDto] `json:"list,omitempty"`
}

type GetCodeFunctionEventSampleResponse struct {
	ResponseBase
	Sample *CodeFunctionEventDto `json:"sample,omitempty"`
}

type GetCodeFunctionQualifiersResponse struct {
	ResponseBase
	Qualifiers *IReadOnlyList[CodeFunctionQualifierDto] `json:"qualifiers,omitempty"`
}

type GetCodeFunctionRunsResponse struct {
	ResponseBase
	Runs []CodeFunctionRunDto `json:"runs"`
}

type InvokeCodeFunctionResponse struct {
	ResponseBase
	StatusCode int          `json:"statusCode,omitempty"`
	Output     *interface{} `json:"output,omitempty"`
	DurationMs int64        `json:"durationMs,omitempty"`
	RequestId  *string      `json:"requestId,omitempty"`
	Logs       *string      `json:"logs,omitempty"`
}

type InvokeMarketplaceFunctionResponse struct {
	ResponseBase
	IsSuccess       bool         `json:"isSuccess,omitempty"`
	Output          *interface{} `json:"output,omitempty"`
	VendorRequestId *string      `json:"vendorRequestId,omitempty"`
}

// @DataContract
type InvokeCodeWorkflowResponse struct {
	ResponseBase
	// @DataMember
	RunId *string `json:"runId,omitempty"`
	// @DataMember
	Status *string `json:"status,omitempty"`
	// @DataMember
	Output *interface{} `json:"output,omitempty"`
	// @DataMember
	DurationMs *int64 `json:"durationMs,omitempty"`
	// @DataMember
	Error *WorkflowRunErrorDto `json:"error,omitempty"`
	// @DataMember
	Run *WorkflowRunDto `json:"run,omitempty"`
}

// @DataContract
type WorkflowRunsResponse struct {
	ResponseBase
	// @DataMember
	List *PaginatedResponse[WorkflowRunListProjection] `json:"list,omitempty"`
}

// @DataContract
type WorkflowRunResponse struct {
	ResponseBase
	// @DataMember
	Run *WorkflowRunDto `json:"run,omitempty"`
}

// @DataContract
type CodeWorkflowResumeLinkResponse struct {
	ResponseBase
	// @DataMember
	RunId *string `json:"runId,omitempty"`
	// @DataMember
	WorkflowId *string `json:"workflowId,omitempty"`
	// @DataMember
	WorkflowName *string `json:"workflowName,omitempty"`
	// @DataMember
	StepId *string `json:"stepId,omitempty"`
	// @DataMember
	StepName *string `json:"stepName,omitempty"`
	// @DataMember
	Mode *string `json:"mode,omitempty"`
	// @DataMember
	Decision *string `json:"decision,omitempty"`
	// @DataMember
	Key *string `json:"key,omitempty"`
	// @DataMember
	AssigneeUserId *string `json:"assigneeUserId,omitempty"`
	// @DataMember
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

// @DataContract
type WorkflowRunLogsResponse struct {
	ResponseBase
	// @DataMember
	List *PaginatedResponse[TenantLogEntryDto] `json:"list,omitempty"`
}

type GetPushTemplateResponse struct {
	ResponseBase
	Item *PushTemplateDto `json:"item,omitempty"`
}

type GetPushTemplatesResponse struct {
	ResponseBase
	List *PaginatedResponse[PushTemplateListProjection] `json:"list,omitempty"`
}

type GetPushMessageContentTokensResponse struct {
	ResponseBase
	Tokens map[string][]string `json:"tokens,omitempty"`
}

type RenderPushResponse struct {
	ResponseBase
	Variables []string `json:"variables,omitempty"`
	Title     *string  `json:"title,omitempty"`
	Body      *string  `json:"body,omitempty"`
	Subtitle  *string  `json:"subtitle,omitempty"`
}

type GetPushSettingsResponse struct {
	ResponseBase
	Settings *PushSettings `json:"settings,omitempty"`
}

type GetPushIntegrationResponse struct {
	ResponseBase
	Item *PushIntegrationDto `json:"item,omitempty"`
}

type GetPushIntegrationsResponse struct {
	ResponseBase
	DefaultIntegrationId *string                                           `json:"defaultIntegrationId,omitempty"`
	List                 *PaginatedResponse[PushIntegrationListProjection] `json:"list,omitempty"`
}

type GetPushDeviceResponse struct {
	ResponseBase
	Item   *PushDeviceDto `json:"item,omitempty"`
	UserId *string        `json:"userId,omitempty"`
}

type GetPushDevicesResponse struct {
	ResponseBase
	List        *PaginatedResponse[PushDeviceListProjection] `json:"list,omitempty"`
	TeamDevices []TeamPushDeviceListProjection               `json:"teamDevices"`
}

type GetNotificationInboxResponse struct {
	ResponseBase
	List *PaginatedResponse[InAppNotificationDto] `json:"list,omitempty"`
}

type GetUnreadCountResponse struct {
	ResponseBase
	Count int64 `json:"count,omitempty"`
}

type MarkNotificationReadResponse struct {
	ResponseBase
}

type MarkAllNotificationsReadResponse struct {
	ResponseBase
}

type GetPaymentsWebhookLogResponse struct {
	ResponseBase
	List *IReadOnlyList[PaymentsWebhookLogEntry] `json:"list,omitempty"`
}

type GetPaymentsWebhookRunsResponse struct {
	ResponseBase
	List *PaginatedResponse[PaymentsWebhookRunDto] `json:"list,omitempty"`
}

type GetPaymentsWebhookRunResponse struct {
	ResponseBase
	Item *PaymentsWebhookRunDetailsDto `json:"item,omitempty"`
}

type GetPaymentsTriggerResponse struct {
	GetTriggerResponse
	Trigger *PaymentTriggerDto `json:"trigger,omitempty"`
}

type GetPaymentsTriggersResponse struct {
	GetTriggersResponse
	List *PaginatedResponse[PaymentTriggerProjectionList] `json:"list,omitempty"`
}

type GetPaymentsIntegrationResponse struct {
	ResponseBase
	Item *PaymentsIntegrationDto `json:"item,omitempty"`
}

type GetPaymentsIntegrationsResponse struct {
	ResponseBase
	List *PaginatedResponse[PaymentsIntegrationListProjection] `json:"list,omitempty"`
}

// @DataContract
type TestPaymentsIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
}

// @DataContract
type StartPaymentsIntegrationTestPaymentResponse struct {
	ResponseBase
	// @DataMember
	PayUrl *string `json:"payUrl,omitempty"`
	// @DataMember
	Reference *string `json:"reference,omitempty"`
	// @DataMember
	AmountMinor int64 `json:"amountMinor,omitempty"`
	// @DataMember
	Currency *string `json:"currency,omitempty"`
}

type GetQuickConnectProvidersResponse struct {
	ResponseBase
	Providers []QuickConnectProviderDto `json:"providers"`
}

type StartIntegrationConnectResponse struct {
	ResponseBase
	AuthorizeUrl *string    `json:"authorizeUrl,omitempty"`
	ConnectId    *string    `json:"connectId,omitempty"`
	RedirectUrl  *string    `json:"redirectUrl,omitempty"`
	ExpiresAt    *time.Time `json:"expiresAt,omitempty"`
}

type GetIntegrationConnectTargetsResponse struct {
	ResponseBase
	ConnectId       *string                 `json:"connectId,omitempty"`
	Module          *string                 `json:"module,omitempty"`
	Provider        *string                 `json:"provider,omitempty"`
	IntegrationName *string                 `json:"integrationName,omitempty"`
	AccountName     *string                 `json:"accountName,omitempty"`
	Targets         []QuickConnectTargetDto `json:"targets"`
}

type DisconnectPaymentsIntegrationConnectResponse struct {
	ResponseBase
	WasConnected     bool `json:"wasConnected,omitempty"`
	ProviderAnswered bool `json:"providerAnswered,omitempty"`
}

type GetLoggingIntegrationResponse struct {
	ResponseBase
	Item *LoggingIntegrationDto `json:"item,omitempty"`
}

type GetLoggingIntegrationsResponse struct {
	ResponseBase
	List *PaginatedResponse[LoggingIntegrationListProjection] `json:"list,omitempty"`
}

// @DataContract
type TestLoggingIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
}

type CleanLogsResponse struct {
	ResponseBase
}

type GetLogsByCorrelationIdResponse struct {
	ResponseBase
	Items *IReadOnlyList[TenantLogEntryDto] `json:"items,omitempty"`
}

type GetLogResponse struct {
	ResponseBase
	Item *TenantLogEntryDto `json:"item,omitempty"`
}

type GetLogsResponse struct {
	ResponseBase
	List *PaginatedResponse[TenantLogEntryDto] `json:"list,omitempty"`
}

type GetLogSettingsResponse struct {
	ResponseBase
	SkipCloudDashboardLogs bool       `json:"skipCloudDashboardLogs,omitempty"`
	SkipHttpBodyMeta       bool       `json:"skipHttpBodyMeta,omitempty"`
	AiChatLoggingEnabled   bool       `json:"aiChatLoggingEnabled,omitempty"`
	HasNorbixLogging       bool       `json:"hasNorbixLogging,omitempty"`
	Env                    string     `json:"env"`
	LastEntryAtUtc         *time.Time `json:"lastEntryAtUtc,omitempty"`
	LastStoredAtUtc        *time.Time `json:"lastStoredAtUtc,omitempty"`
	StorageWarning         *string    `json:"storageWarning,omitempty"`
}

type SaveLogSettingsResponse struct {
	ResponseBase
}

type GetAgentOnboardingResponse struct {
	ResponseBase
	Prompt           *string                  `json:"prompt,omitempty"`
	HubUrl           *string                  `json:"hubUrl,omitempty"`
	ApiUrl           *string                  `json:"apiUrl,omitempty"`
	McpUrl           *string                  `json:"mcpUrl,omitempty"`
	DocsUrl          *string                  `json:"docsUrl,omitempty"`
	InstallationType *string                  `json:"installationType,omitempty"`
	Snippets         []AgentOnboardingSnippet `json:"snippets,omitempty"`
}

type GetAiContextResponse struct {
	ResponseBase
	Version   *string                  `json:"version,omitempty"`
	Unchanged bool                     `json:"unchanged,omitempty"`
	Context   *AiProjectContextWireDto `json:"context,omitempty"`
	Markdown  *string                  `json:"markdown,omitempty"`
}

type GetAiToolsResponse struct {
	ResponseBase
	Tools []AiToolManifestItem `json:"tools,omitempty"`
}

type InvokeAiToolResponse struct {
	ResponseBase
	Result *string `json:"result,omitempty"`
}

type ScaffoldProjectResponse struct {
	ResponseBase
	Mode     *string              `json:"mode,omitempty"`
	Env      *string              `json:"env,omitempty"`
	Valid    bool                 `json:"valid,omitempty"`
	Plan     []ScaffoldStep       `json:"plan,omitempty"`
	Defaults []string             `json:"defaults,omitempty"`
	Issues   []ScaffoldIssue      `json:"issues,omitempty"`
	Report   *ScaffoldApplyReport `json:"report,omitempty"`
}

type ValidateSchemaResponse struct {
	ResponseBase
	Valid       bool            `json:"valid,omitempty"`
	Issues      []ScaffoldIssue `json:"issues,omitempty"`
	Collections []string        `json:"collections,omitempty"`
	Warnings    []ScaffoldIssue `json:"warnings,omitempty"`
}

type RenderTemplatePreviewResponse struct {
	ResponseBase
	Preview *TemplatePreview `json:"preview,omitempty"`
}

type GetProjectBriefResponse struct {
	ResponseBase
	ProjectId *string                      `json:"projectId,omitempty"`
	Snapshot  *ProjectBriefSnapshotWireDto `json:"snapshot,omitempty"`
	Events    []ProjectBriefEventWireDto   `json:"events,omitempty"`
	LastSeq   int64                        `json:"lastSeq,omitempty"`
}

type GetAppTemplatesResponse struct {
	ResponseBase
	Templates []AppTemplateCardDto `json:"templates"`
}

type GetAppTemplateResponse struct {
	ResponseBase
	Template        *AppTemplateCardDto            `json:"template,omitempty"`
	Guide           *string                        `json:"guide,omitempty"`
	CollectionSpecs []AppTemplateCollectionSpecDto `json:"collectionSpecs"`
}

type SearchSchemaTemplatesResponse struct {
	ResponseBase
	Total     int                     `json:"total,omitempty"`
	Templates []SchemaTemplateCardDto `json:"templates"`
}

type GetEntityGraphResponse struct {
	ResponseBase
	Capped   bool                   `json:"capped,omitempty"`
	Unknown  []string               `json:"unknown"`
	Entities []EntityGraphEntityDto `json:"entities"`
}

type GetAiTriggersResponse struct {
	GetTriggersResponse
	List *PaginatedResponse[AiTriggerProjectionList] `json:"list,omitempty"`
}

type GetAiTriggerResponse struct {
	GetTriggerResponse
	Trigger *AiTriggerDto `json:"trigger,omitempty"`
}

type AuthDeviceStartResponse struct {
	ResponseBase
	DeviceCode              *string `json:"deviceCode,omitempty"`
	UserCode                *string `json:"userCode,omitempty"`
	VerificationUri         *string `json:"verificationUri,omitempty"`
	VerificationUriComplete *string `json:"verificationUriComplete,omitempty"`
	SignInText              *string `json:"signInText,omitempty"`
	ExpiresIn               int     `json:"expiresIn,omitempty"`
	Interval                int     `json:"interval,omitempty"`
}

type AuthDeviceTokenResponse struct {
	ResponseBase
	Error            *string `json:"error,omitempty"`
	ErrorDescription *string `json:"errorDescription,omitempty"`
	ErrorCode        *string `json:"errorCode,omitempty"`
	Reason           *string `json:"reason,omitempty"`
	BearerToken      *string `json:"bearerToken,omitempty"`
	RefreshToken     *string `json:"refreshToken,omitempty"`
	ExpiresIn        *int    `json:"expiresIn,omitempty"`
	ClientId         *string `json:"clientId,omitempty"`
	UserId           *string `json:"userId,omitempty"`
	UserName         *string `json:"userName,omitempty"`
	DisplayName      *string `json:"displayName,omitempty"`
	AccountId        *string `json:"accountId,omitempty"`
	ProjectId        *string `json:"projectId,omitempty"`
}

type AuthDeviceConsentResponse struct {
	ResponseBase
	ClientName   string              `json:"clientName"`
	DeviceName   string              `json:"deviceName"`
	UserCode     string              `json:"userCode"`
	ProjectId    *string             `json:"projectId,omitempty"`
	AccountRoles []AiRoleDto         `json:"accountRoles"`
	Projects     []AiProjectRolesDto `json:"projects"`
}

type AuthDeviceConsentDecisionResponse struct {
	ResponseBase
}

type OAuthConsentResponse struct {
	ResponseBase
	ClientName         string              `json:"clientName"`
	RedirectHost       string              `json:"redirectHost"`
	ClientHost         string              `json:"clientHost"`
	RedirectIsLoopback bool                `json:"redirectIsLoopback,omitempty"`
	ConsentTicket      string              `json:"consentTicket"`
	AccountRoles       []AiRoleDto         `json:"accountRoles"`
	Projects           []AiProjectRolesDto `json:"projects"`
}

type OAuthConsentDecisionResponse struct {
	ResponseBase
	RedirectUrl *string `json:"redirectUrl,omitempty"`
}

type GetEmbeddingIntegrationResponse struct {
	ResponseBase
	Item *EmbeddingIntegrationDto `json:"item,omitempty"`
}

type GetEmbeddingIntegrationsResponse struct {
	ResponseBase
	List *PaginatedResponse[EmbeddingIntegrationListProjection] `json:"list,omitempty"`
}

// @DataContract
type TestEmbeddingIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Dimension *int `json:"dimension,omitempty"`
	// @DataMember
	LatencyMs *int64 `json:"latencyMs,omitempty"`
	// @DataMember
	TotalTokens *int `json:"totalTokens,omitempty"`
}

type GetLlmIntegrationResponse struct {
	ResponseBase
	Item *interface{} `json:"item,omitempty"`
}

type GetLlmIntegrationsResponse struct {
	ResponseBase
	DefaultIntegrationId *string                                          `json:"defaultIntegrationId,omitempty"`
	List                 *PaginatedResponse[LlmIntegrationListProjection] `json:"list,omitempty"`
}

type GetLlmModelSuggestionsResponse struct {
	ResponseBase
	Items []LlmModelSuggestionDto `json:"items"`
}

// @DataContract
type TestLlmIntegrationResponse struct {
	ResponseBase
	// @DataMember
	Items *IReadOnlyList[IntegrationTestResultItemDto] `json:"items,omitempty"`
}

type GetMcpIntegrationResponse struct {
	ResponseBase
	Item *interface{} `json:"item,omitempty"`
}

type GetMcpIntegrationsResponse struct {
	ResponseBase
	DefaultIntegrationId *string                                          `json:"defaultIntegrationId,omitempty"`
	List                 *PaginatedResponse[McpIntegrationListProjection] `json:"list,omitempty"`
}

type GetWebhookIntegrationResponse struct {
	ResponseBase
	Item *WebhookIntegrationDto `json:"item,omitempty"`
}

type RevealWebhookIntegrationSecretResponse struct {
	ResponseBase
	SigningSecret *string `json:"signingSecret,omitempty"`
}

type RotateWebhookIntegrationSecretResponse struct {
	ResponseBase
	SigningSecret *string `json:"signingSecret,omitempty"`
}

type HttpResult struct {
	ResponseText          *string             `json:"responseText,omitempty"`
	ResponseStream        []byte              `json:"responseStream,omitempty"`
	FileInfo              *FileInfo           `json:"fileInfo,omitempty"`
	VirtualFile           *IVirtualFile       `json:"virtualFile,omitempty"`
	ContentType           *string             `json:"contentType,omitempty"`
	Headers               map[string]string   `json:"headers,omitempty"`
	Cookies               []Cookie            `json:"cookies,omitempty"`
	ETag                  *string             `json:"eTag,omitempty"`
	Age                   *time.Duration      `json:"age,omitempty"`
	MaxAge                *time.Duration      `json:"maxAge,omitempty"`
	Expires               *time.Time          `json:"expires,omitempty"`
	LastModified          *time.Time          `json:"lastModified,omitempty"`
	CacheControl          CacheControl        `json:"cacheControl,omitempty"`
	ResultScope           *Func[IDisposable]  `json:"resultScope,omitempty"`
	AllowsPartialResponse bool                `json:"allowsPartialResponse,omitempty"`
	Options               map[string]string   `json:"options,omitempty"`
	Status                int                 `json:"status,omitempty"`
	StatusCode            HttpStatusCode      `json:"statusCode,omitempty"`
	StatusDescription     *string             `json:"statusDescription,omitempty"`
	Response              *interface{}        `json:"response,omitempty"`
	ResponseFilter        *IContentTypeWriter `json:"responseFilter,omitempty"`
	RequestContext        *IRequest           `json:"requestContext,omitempty"`
	View                  *string             `json:"view,omitempty"`
	Template              *string             `json:"template,omitempty"`
	PaddingLength         int                 `json:"paddingLength,omitempty"`
	IsPartialRequest      bool                `json:"isPartialRequest,omitempty"`
}

type SaveWebhookDestinationResponse struct {
	ResponseBase
	DestinationId *string `json:"destinationId,omitempty"`
}

type GetSchedulerTaskResponse struct {
	ResponseBase
	Item *SchedulerTaskDto `json:"item,omitempty"`
}

type GetSchedulerTasksResponse struct {
	ResponseBase
	List *PaginatedResponse[SchedulerTaskListProjection] `json:"list,omitempty"`
}

type GetSchedulerTaskRunsResponse struct {
	ResponseBase
	LogsEnabled bool                  `json:"logsEnabled,omitempty"`
	Runs        []SchedulerTaskRunDto `json:"runs"`
}

type ResolveResourcesResponse struct {
	ResponseBase
	Resolved IReadOnlyList[ResolvedResourceEntry] `json:"resolved"`
}

type GetUserAiPlanResponse struct {
	ResponseBase
	Item *UserAiPlanDto `json:"item,omitempty"`
}

type GetContactResponse struct {
	ResponseBase
	Item *UserDto `json:"item,omitempty"`
}

type GetAllContactsResponse struct {
	ResponseBase
	Items      *IReadOnlyList[UserDto] `json:"items,omitempty"`
	NextCursor *string                 `json:"nextCursor,omitempty"`
}

type RepairContactRolesResponse struct {
	ResponseBase
	Result *ContactRolesRepairDto `json:"result,omitempty"`
}

type GetFileResponse struct {
	ResponseBase
	File      *FileResourceRefDto `json:"file,omitempty"`
	IsPublic  *bool               `json:"isPublic,omitempty"`
	PublicUrl *string             `json:"publicUrl,omitempty"`
}

type GetFolderFilesResponse struct {
	ResponseBase
	List          *PaginatedResponse[FileResourceRefDto] `json:"list,omitempty"`
	Folders       *IList[string]                         `json:"folders,omitempty"`
	PublicFolders *IList[PublicFolderDto]                `json:"publicFolders,omitempty"`
}

type ImportFileFromLinkResponse struct {
	ResponseBase
	Path        *string `json:"path,omitempty"`
	FileName    *string `json:"fileName,omitempty"`
	SizeBytes   *int64  `json:"sizeBytes,omitempty"`
	ContentType *string `json:"contentType,omitempty"`
	Verified    *bool   `json:"verified,omitempty"`
}

type RequestFileUploadLinkResponse struct {
	ResponseBase
	UploadUrl   *string `json:"uploadUrl,omitempty"`
	Method      *string `json:"method,omitempty"`
	ContentType *string `json:"contentType,omitempty"`
	Next        *string `json:"next,omitempty"`
}

type GetCollectionImportResponse struct {
	ResponseBase
	Result *CollectionImportDto `json:"result,omitempty"`
}

type GetCollectionImportsResponse struct {
	ResponseBase
	Result *PaginatedResponse[CollectionImportDto] `json:"result,omitempty"`
}

type RequestImportUploadUrlResponse struct {
	ResponseBase
	Result *ImportUploadTargetDto `json:"result,omitempty"`
}

type AnalyzeImportFileResponse struct {
	ResponseBase
	Result *ImportFileAnalysisDto `json:"result,omitempty"`
}

type GetEmailCampaignResponse struct {
	ResponseBase
	Item *EmailCampaignDto `json:"item,omitempty"`
}

type GetEmailCampaignsResponse struct {
	ResponseBase
	List *PaginatedResponse[EmailCampaignListProjection] `json:"list,omitempty"`
}

type GetEmailCampaignBatchesResponse struct {
	ResponseBase
	List *PaginatedResponse[EmailCampaignBatchDto] `json:"list,omitempty"`
}

type GetEmailCampaignBatchNotificationResponse struct {
	ResponseBase
	CampaignNotification *EmailCampaignBatchNotificationDto `json:"campaignNotification,omitempty"`
}

type GetEmailCampaignBatchNotificationsResponse struct {
	ResponseBase
	BatchStatusHistory []BatchStatusChangeEntryDto                           `json:"batchStatusHistory,omitempty"`
	List               *PaginatedResponse[EmailCampaignBatchNotificationDto] `json:"list,omitempty"`
}

type GetEmailCampaignStatisticsResponse struct {
	ResponseBase
	Stats *CampaignStatsDto `json:"stats,omitempty"`
}

type PreviewEmailNotificationResponse struct {
	ResponseBase
	Subject *string `json:"subject,omitempty"`
	Body    *string `json:"body,omitempty"`
}

// @DataContract
type RetryFailedEmailNotificationsResponse struct {
	ResponseBase
	// @DataMember
	RetryRequestId *string `json:"retryRequestId,omitempty"`
	// @DataMember
	Selected int `json:"selected,omitempty"`
	// @DataMember
	Skipped map[string]int `json:"skipped,omitempty"`
	// @DataMember
	Replayed bool `json:"replayed,omitempty"`
	// @DataMember
	Warning *string `json:"warning,omitempty"`
}

type GetEmailCampaignMessagesResponse struct {
	ResponseBase
	List *PaginatedResponse[EmailCampaignBatchNotificationDto] `json:"list,omitempty"`
}

type GetSmsCampaignResponse struct {
	ResponseBase
	SmsCampaign *SmsCampaignDto `json:"smsCampaign,omitempty"`
}

type GetSmsCampaignsResponse struct {
	ResponseBase
	List *PaginatedResponse[SmsCampaignDto] `json:"list,omitempty"`
}

type GetSmsCampaignBatchesResponse struct {
	ResponseBase
	List *PaginatedResponse[SmsCampaignBatchDto] `json:"list,omitempty"`
}

type GetSmsCampaignBatchNotificationResponse struct {
	ResponseBase
	CampaignNotification *SmsCampaignBatchNotificationDto `json:"campaignNotification,omitempty"`
}

type GetSmsCampaignBatchNotificationsResponse struct {
	ResponseBase
	BatchStatusHistory []BatchStatusChangeEntryDto                         `json:"batchStatusHistory,omitempty"`
	List               *PaginatedResponse[SmsCampaignBatchNotificationDto] `json:"list,omitempty"`
}

type GetSmsCampaignStatisticsResponse struct {
	ResponseBase
	Stats *CampaignStatsDto `json:"stats,omitempty"`
}

type PreviewSmsNotificationResponse struct {
	ResponseBase
	Body *string `json:"body,omitempty"`
}

// @DataContract
type RetryFailedSmsNotificationsResponse struct {
	ResponseBase
	// @DataMember
	RetryRequestId *string `json:"retryRequestId,omitempty"`
	// @DataMember
	Selected int `json:"selected,omitempty"`
	// @DataMember
	Skipped map[string]int `json:"skipped,omitempty"`
	// @DataMember
	Replayed bool `json:"replayed,omitempty"`
	// @DataMember
	Warning *string `json:"warning,omitempty"`
}

type GetSmsCampaignMessagesResponse struct {
	ResponseBase
	List *PaginatedResponse[SmsCampaignBatchNotificationDto] `json:"list,omitempty"`
}

type GetPushCampaignAudienceCountResponse struct {
	ResponseBase
	Result *PushAudienceCountDto `json:"result,omitempty"`
}

type GetPushCampaignResponse struct {
	ResponseBase
	Item *PushCampaignDto `json:"item,omitempty"`
}

type GetPushCampaignsResponse struct {
	ResponseBase
	List *PaginatedResponse[PushCampaignDto] `json:"list,omitempty"`
}

type GetPushCampaignBatchesResponse struct {
	ResponseBase
	List *PaginatedResponse[PushCampaignBatchDto] `json:"list,omitempty"`
}

type GetPushCampaignBatchNotificationResponse struct {
	ResponseBase
	CampaignNotification *PushCampaignBatchNotificationDto `json:"campaignNotification,omitempty"`
}

type GetPushCampaignBatchNotificationsResponse struct {
	ResponseBase
	BatchStatusHistory []BatchStatusChangeEntryDto                          `json:"batchStatusHistory,omitempty"`
	List               *PaginatedResponse[PushCampaignBatchNotificationDto] `json:"list,omitempty"`
}

type GetPushCampaignStatisticsResponse struct {
	ResponseBase
	Stats *CampaignStatsDto `json:"stats,omitempty"`
}

type PreviewPushNotificationResponse struct {
	ResponseBase
	Title    *string `json:"title,omitempty"`
	Body     *string `json:"body,omitempty"`
	Subtitle *string `json:"subtitle,omitempty"`
}

// @DataContract
type RetryFailedPushNotificationsResponse struct {
	ResponseBase
	// @DataMember
	RetryRequestId *string `json:"retryRequestId,omitempty"`
	// @DataMember
	Selected int `json:"selected,omitempty"`
	// @DataMember
	Skipped map[string]int `json:"skipped,omitempty"`
	// @DataMember
	Replayed bool `json:"replayed,omitempty"`
	// @DataMember
	Warning *string `json:"warning,omitempty"`
}

type GetPushCampaignMessagesResponse struct {
	ResponseBase
	List *PaginatedResponse[PushCampaignBatchNotificationDto] `json:"list,omitempty"`
}

type GetComplianceSettingsResponse struct {
	ResponseBase
	Settings *ProjectComplianceDto `json:"settings,omitempty"`
}

type GetLegalHoldsResponse struct {
	ResponseBase
	Holds []LegalHoldDto `json:"holds"`
}

type GetDsarRequestsResponse struct {
	ResponseBase
	Requests []DsarRequestDto `json:"requests"`
}

type GetComplianceAuditLogResponse struct {
	ResponseBase
	Entries []ComplianceAuditEntryDto `json:"entries"`
}

type GetAccountComplianceResponse struct {
	ResponseBase
	Settings *AccountComplianceDto `json:"settings,omitempty"`
}

type GetSupportCaseResponse struct {
	ResponseBase
	Result *SupportCaseDetailDto `json:"result,omitempty"`
}

type GetSupportCasesResponse struct {
	ResponseBase
	List *PaginatedResponse[SupportCaseListProjection] `json:"list,omitempty"`
}

type ReportNorbixIssueResponse struct {
	ResponseBase
	CaseId          *string `json:"caseId,omitempty"`
	AlreadyReported bool    `json:"alreadyReported,omitempty"`
	TimesReported   int     `json:"timesReported,omitempty"`
}

type GetSupportCaseAttachmentsResponse struct {
	ResponseBase
	Result []SupportCaseAttachmentDto `json:"result,omitempty"`
}

type GetDiagnosticPacksResponse struct {
	ResponseBase
	Packs []DiagnosticPackDescriptorDto `json:"packs,omitempty"`
}

type RunDiagnosticPackResponse struct {
	ResponseBase
	Result *DiagnosticPackRunResultDto `json:"result,omitempty"`
}

type GetDiagnosticEchoResponse struct {
	ResponseBase
	Result *DiagnosticEchoDto `json:"result,omitempty"`
}

type ReadDiagnosticEventsResponse struct {
	ResponseBase
	Result *DiagnosticEventsPageDto `json:"result,omitempty"`
}

type QueryDiagnosticLogsResponse struct {
	ResponseBase
	Result *DiagnosticLogsResponse `json:"result,omitempty"`
}

type InspectDiagnosticRedisResponse struct {
	ResponseBase
	Result *DiagnosticRedisInspectDto `json:"result,omitempty"`
}

type RunDiagnosticHealthCheckResponse struct {
	ResponseBase
	Result *DiagnosticHealthCheckDto `json:"result,omitempty"`
}

// @Route("/{version}/code/enable", "PUT")
type EnableCode struct {
	CodeMashRequestBase
}

func (EnableCode) CreateResponse() (r EmptyResponse) { return }
func (EnableCode) HttpMethod() string                { return "PUT" }

// @Route("/{version}/code/disable", "PUT")
type DisableCode struct {
	CodeMashRequestBase
}

func (DisableCode) CreateResponse() (r EmptyResponse) { return }
func (DisableCode) HttpMethod() string                { return "PUT" }

// @Route("/{version}/code/integrations", "GET")
type GetCodeIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetCodeIntegrations) CreateResponse() (r GetCodeIntegrationsResponse) { return }
func (GetCodeIntegrations) HttpMethod() string                              { return "GET" }

// @Route("/{version}/code/integrations/{id}", "GET")
type GetCodeIntegration struct {
	CodeMashRequestBase
	/** @description Integration id, from get_code_integrations. */
	// @ApiMember(Description="Integration id, from get_code_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (GetCodeIntegration) CreateResponse() (r GetCodeIntegrationResponse) { return }
func (GetCodeIntegration) HttpMethod() string                             { return "GET" }

// @Route("/{version}/code/integrations", "POST")
// @DataContract
type SaveCodeIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveCodeIntegration) CreateResponse() (r IdResponse) { return }
func (SaveCodeIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/code/integrations/test", "POST")
type TestCodeIntegration struct {
	CodeMashRequestBase
	/** @description Integration id, from get_code_integrations. */
	// @ApiMember(Description="Integration id, from get_code_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (TestCodeIntegration) CreateResponse() (r TestCodeIntegrationResponse) { return }
func (TestCodeIntegration) HttpMethod() string                              { return "POST" }

// @Route("/{version}/code/integrations/confirm-human-delivery", "POST")
// @DataContract
type ConfirmCodeIntegrationHumanDeliveryRequest struct {
	CodeMashRequestBase
	/** @description Integration id, from get_code_integrations. */
	// @DataMember
	// @ApiMember(Description="Integration id, from get_code_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (ConfirmCodeIntegrationHumanDeliveryRequest) CreateResponse() (r EmptyResponse) { return }
func (ConfirmCodeIntegrationHumanDeliveryRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/code/integrations/{Id}", "DELETE")
type DeleteCodeIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Integration id, from get_code_integrations. */
	// @ApiMember(Description="Integration id, from get_code_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteCodeIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteCodeIntegrationRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/code/integrations/{Id}/enable", "PUT")
type EnableCodeIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Integration id, from get_code_integrations. */
	// @ApiMember(Description="Integration id, from get_code_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnableCodeIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableCodeIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/code/integrations/{Id}/disable", "PUT")
type DisableCodeIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Integration id, from get_code_integrations. */
	// @ApiMember(Description="Integration id, from get_code_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisableCodeIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableCodeIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/code/marketplace/listings", "GET")
type GetMarketplaceListings struct {
	CodeMashListPaginationRequestBase
	/** @description Filter by one or more categories (Crm, Erp, Communication, etc.). */
	// @ApiMember(Description="Filter by one or more categories (Crm, Erp, Communication, etc.).")
	Categories []MarketplaceCategory `json:"categories,omitempty"`
	/** @description Filter by transport (Mcp, Rest, Code). */
	// @ApiMember(Description="Filter by transport (Mcp, Rest, Code).")
	Transports []MarketplaceTransport `json:"transports,omitempty"`
	/** @description Free-text search over the listing's display name, vendor, and description. */
	// @ApiMember(Description="Free-text search over the listing's display name, vendor, and description.")
	Search *string `json:"search,omitempty"`
	/** @description If true, return only listings curated and verified by Norbix. */
	// @ApiMember(Description="If true, return only listings curated and verified by Norbix.")
	OfficialOnly *bool `json:"officialOnly,omitempty"`
	/** @description Filter by curated tag slugs (e.g. ai-llm, messaging, crm). Matches listings carrying any of the given tags. */
	// @ApiMember(Description="Filter by curated tag slugs (e.g. ai-llm, messaging, crm). Matches listings carrying any of the given tags.")
	Tags []string `json:"tags,omitempty"`
	/** @description Connector (the default) or Workflow: a curated workflow to install as a draft with install_marketplace_workflow. */
	// @ApiMember(Description="Connector (the default) or Workflow: a curated workflow to install as a draft with install_marketplace_workflow.")
	Kind *MarketplaceListingKind `json:"kind,omitempty"`
}

func (GetMarketplaceListings) CreateResponse() (r GetMarketplaceListingsResponse) { return }
func (GetMarketplaceListings) HttpMethod() string                                 { return "GET" }

// @Route("/{version}/code/marketplace/listings/{ListingViewId}/functions/{FunctionKey}/tokens", "GET")
type GetMarketplaceListingFunctionTokens struct {
	CodeMashRequestBase
	/** @description Marketplace listing view id, from get_marketplace_listings. */
	// @ApiMember(Description="Marketplace listing view id, from get_marketplace_listings.", IsRequired=true)
	ListingViewId string `json:"listingViewId"`
	/** @description Function key on the listing, from get_marketplace_listings. */
	// @ApiMember(Description="Function key on the listing, from get_marketplace_listings.", IsRequired=true)
	FunctionKey string `json:"functionKey"`
}

func (GetMarketplaceListingFunctionTokens) CreateResponse() (r GetMarketplaceTokensResponse) { return }
func (GetMarketplaceListingFunctionTokens) HttpMethod() string                               { return "GET" }

// @Route("/{version}/code/marketplace/integrations", "GET")
type GetMarketplaceIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetMarketplaceIntegrations) CreateResponse() (r GetMarketplaceIntegrationsResponse) { return }
func (GetMarketplaceIntegrations) HttpMethod() string                                     { return "GET" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}", "GET")
type GetMarketplaceIntegration struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (GetMarketplaceIntegration) CreateResponse() (r GetMarketplaceIntegrationResponse) { return }
func (GetMarketplaceIntegration) HttpMethod() string                                    { return "GET" }

// @Route("/{version}/code/marketplace/integrations", "POST")
// @DataContract
type SaveMarketplaceIntegration struct {
	CodeMashRequestBase
	/** @description The marketplace integration to install, from a get_marketplace_listings entry. */
	// @DataMember
	// @ApiMember(Description="The marketplace integration to install, from a get_marketplace_listings entry.", IsRequired=true)
	Integration MarketplaceIntegrationDto `json:"integration"`
	// @DataMember
	Secrets map[string]string `json:"secrets"`
}

func (SaveMarketplaceIntegration) CreateResponse() (r IdResponse) { return }
func (SaveMarketplaceIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}", "DELETE")
type DeleteMarketplaceIntegration struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (DeleteMarketplaceIntegration) CreateResponse() (r IdResponse) { return }
func (DeleteMarketplaceIntegration) HttpMethod() string             { return "DELETE" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/enable", "POST")
type EnableMarketplaceIntegration struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (EnableMarketplaceIntegration) CreateResponse() (r IdResponse) { return }
func (EnableMarketplaceIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/disable", "POST")
type DisableMarketplaceIntegration struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (DisableMarketplaceIntegration) CreateResponse() (r IdResponse) { return }
func (DisableMarketplaceIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/functions", "GET")
type GetMarketplaceFunctions struct {
	CodeMashListPaginationRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (GetMarketplaceFunctions) CreateResponse() (r GetMarketplaceFunctionsResponse) { return }
func (GetMarketplaceFunctions) HttpMethod() string                                  { return "GET" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/functions/{FunctionViewId}", "GET")
type GetMarketplaceFunction struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	/** @description Function view id, from get_marketplace_functions. */
	// @ApiMember(Description="Function view id, from get_marketplace_functions.", IsRequired=true)
	FunctionViewId string `json:"functionViewId"`
}

func (GetMarketplaceFunction) CreateResponse() (r GetMarketplaceFunctionResponse) { return }
func (GetMarketplaceFunction) HttpMethod() string                                 { return "GET" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/functions", "POST")
// @DataContract
type SaveMarketplaceFunction struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @DataMember
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	/** @description The function to create: functionKey, displayName, description, and one mapping per vendor function parameter. */
	// @DataMember
	// @ApiMember(Description="The function to create: functionKey, displayName, description, and one mapping per vendor function parameter.", IsRequired=true)
	Function MarketplaceFunctionDto `json:"function"`
}

func (SaveMarketplaceFunction) CreateResponse() (r IdResponse) { return }
func (SaveMarketplaceFunction) HttpMethod() string             { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/functions/{FunctionViewId}", "DELETE")
type DeleteMarketplaceFunction struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	/** @description Function view id, from get_marketplace_functions. */
	// @ApiMember(Description="Function view id, from get_marketplace_functions.", IsRequired=true)
	FunctionViewId string `json:"functionViewId"`
}

func (DeleteMarketplaceFunction) CreateResponse() (r IdResponse) { return }
func (DeleteMarketplaceFunction) HttpMethod() string             { return "DELETE" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/functions/{FunctionViewId}/enable", "POST")
type EnableMarketplaceFunction struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	/** @description Function view id, from get_marketplace_functions. */
	// @ApiMember(Description="Function view id, from get_marketplace_functions.", IsRequired=true)
	FunctionViewId string `json:"functionViewId"`
}

func (EnableMarketplaceFunction) CreateResponse() (r IdResponse) { return }
func (EnableMarketplaceFunction) HttpMethod() string             { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/functions/{FunctionViewId}/disable", "POST")
type DisableMarketplaceFunction struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	/** @description Function view id, from get_marketplace_functions. */
	// @ApiMember(Description="Function view id, from get_marketplace_functions.", IsRequired=true)
	FunctionViewId string `json:"functionViewId"`
}

func (DisableMarketplaceFunction) CreateResponse() (r IdResponse) { return }
func (DisableMarketplaceFunction) HttpMethod() string             { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/functions/{FunctionViewId}/tokens", "GET")
type GetMarketplaceFunctionTokens struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	/** @description Function view id, from get_marketplace_functions. */
	// @ApiMember(Description="Function view id, from get_marketplace_functions.", IsRequired=true)
	FunctionViewId string `json:"functionViewId"`
}

func (GetMarketplaceFunctionTokens) CreateResponse() (r GetMarketplaceTokensResponse) { return }
func (GetMarketplaceFunctionTokens) HttpMethod() string                               { return "GET" }

// @Route("/{version}/code/marketplace/functions/{FunctionViewId}/invoke", "POST")
// @DataContract
type InvokeMarketplaceFunction struct {
	CodeMashRequestBase
	/** @description Function view id (func_…), from get_marketplace_functions. */
	// @DataMember
	// @ApiMember(Description="Function view id (func_…), from get_marketplace_functions.", IsRequired=true)
	FunctionViewId string `json:"functionViewId"`
	// @DataMember
	Payload map[string]interface{} `json:"payload"`
}

func (InvokeMarketplaceFunction) CreateResponse() (r InvokeMarketplaceFunctionResponse) { return }
func (InvokeMarketplaceFunction) HttpMethod() string                                    { return "POST" }

// @Route("/{version}/code/marketplace/listings/{ListingViewId}", "GET")
type GetMarketplaceListing struct {
	CodeMashRequestBase
	/** @description Listing view id (ml_…), from get_marketplace_listings. */
	// @ApiMember(Description="Listing view id (ml_…), from get_marketplace_listings.", IsRequired=true)
	ListingViewId string `json:"listingViewId"`
}

func (GetMarketplaceListing) CreateResponse() (r GetMarketplaceListingResponse) { return }
func (GetMarketplaceListing) HttpMethod() string                                { return "GET" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/test", "POST")
type TestMarketplaceIntegration struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (TestMarketplaceIntegration) CreateResponse() (r TestMarketplaceIntegrationResponse) { return }
func (TestMarketplaceIntegration) HttpMethod() string                                     { return "POST" }

// @Route("/{version}/integrations/connect/providers", "GET")
type GetQuickConnectProviders struct {
	RequestBase
	Module *string `json:"module,omitempty"`
}

func (GetQuickConnectProviders) CreateResponse() (r GetQuickConnectProvidersResponse) { return }
func (GetQuickConnectProviders) HttpMethod() string                                   { return "GET" }

// @Route("/{version}/payments/integrations/connect/start", "POST")
type StartPaymentsIntegrationConnect struct {
	CodeMashRequestBase
	/** @description Provider key from get_quick_connect_providers, e.g. woocommerce. */
	// @ApiMember(Description="Provider key from get_quick_connect_providers, e.g. woocommerce.", IsRequired=true)
	Provider string `json:"provider"`
	/** @description The name the new integration gets. */
	// @ApiMember(Description="The name the new integration gets.", IsRequired=true)
	IntegrationName string `json:"integrationName"`
	/** @description The provider's mode (test or live) when the provider has modes. */
	// @ApiMember(Description="The provider's mode (test or live) when the provider has modes.")
	Mode *string `json:"mode,omitempty"`
	/** @description The inputs the provider needs before its page opens, e.g. { "storeUrl": "https://shop.example.com" }. */
	// @ApiMember(Description="The inputs the provider needs before its page opens, e.g. { \"storeUrl\": \"https://shop.example.com\" }.")
	Input map[string]string `json:"input,omitempty"`
	/** @description Reconnect: the integration view id the new connection replaces. */
	// @ApiMember(Description="Reconnect: the integration view id the new connection replaces.")
	IntegrationId *string `json:"integrationId,omitempty"`
}

func (StartPaymentsIntegrationConnect) CreateResponse() (r StartIntegrationConnectResponse) { return }
func (StartPaymentsIntegrationConnect) HttpMethod() string                                  { return "POST" }

// @Route("/{version}/integrations/connect/{ConnectId}/targets", "GET")
type GetIntegrationConnectTargets struct {
	CodeMashRequestBase
	ConnectId string `json:"connectId"`
}

func (GetIntegrationConnectTargets) CreateResponse() (r GetIntegrationConnectTargetsResponse) { return }
func (GetIntegrationConnectTargets) HttpMethod() string                                       { return "GET" }

// @Route("/{version}/payments/integrations/connect/{ConnectId}/complete", "POST")
type CompletePaymentsIntegrationConnect struct {
	CodeMashRequestBase
	ConnectId string `json:"connectId"`
	/** @description The id of the account (profile, shop) from the targets list. */
	// @ApiMember(Description="The id of the account (profile, shop) from the targets list.", IsRequired=true)
	TargetId string `json:"targetId"`
	/** @description Enable the integration right away. */
	// @ApiMember(Description="Enable the integration right away.")
	IsEnabled bool `json:"isEnabled,omitempty"`
}

func (CompletePaymentsIntegrationConnect) CreateResponse() (r IdResponse) { return }
func (CompletePaymentsIntegrationConnect) HttpMethod() string             { return "POST" }

// @Route("/{version}/payments/integrations/{Id}/connect/disconnect", "POST")
type DisconnectPaymentsIntegrationConnect struct {
	CodeMashRequestBase
	/** @description Integration view id. */
	// @ApiMember(Description="Integration view id.", IsRequired=true)
	Id string `json:"id"`
}

func (DisconnectPaymentsIntegrationConnect) CreateResponse() (r DisconnectPaymentsIntegrationConnectResponse) {
	return
}
func (DisconnectPaymentsIntegrationConnect) HttpMethod() string { return "POST" }

// @Route("/internal/_typegen", "GET")
type InternalsTypeGen struct {
	Typegen0SmtpEmailIntegrationRequest                        *SmtpEmailIntegrationRequest                       `json:"typegen_0_SmtpEmailIntegrationRequest,omitempty"`
	Typegen1AwsSesEmailIntegrationRequest                      *AwsSesEmailIntegrationRequest                     `json:"typegen_1_AwsSesEmailIntegrationRequest,omitempty"`
	Typegen2SendGridEmailIntegrationRequest                    *SendGridEmailIntegrationRequest                   `json:"typegen_2_SendGridEmailIntegrationRequest,omitempty"`
	Typegen3MailGunEmailIntegrationRequest                     *MailGunEmailIntegrationRequest                    `json:"typegen_3_MailGunEmailIntegrationRequest,omitempty"`
	Typegen3aAzureCommunicationEmailIntegrationRequest         *AzureCommunicationEmailIntegrationRequest         `json:"typegen_3a_AzureCommunicationEmailIntegrationRequest,omitempty"`
	Typegen297FakeEmailIntegrationRequest                      *FakeEmailIntegrationRequest                       `json:"typegen_297_FakeEmailIntegrationRequest,omitempty"`
	Typegen4EmailToAllUsersDeliverySettingsRequest             *EmailToAllUsersDeliverySettingsRequest            `json:"typegen_4_EmailToAllUsersDeliverySettingsRequest,omitempty"`
	Typegen5EmailToAccountUsersDeliverySettingsRequest         *EmailToAccountUsersDeliverySettingsRequest        `json:"typegen_5_EmailToAccountUsersDeliverySettingsRequest,omitempty"`
	Typegen6EmailToCollectionRecordsDeliverySettingsRequest    *EmailToCollectionRecordsDeliverySettingsRequest   `json:"typegen_6_EmailToCollectionRecordsDeliverySettingsRequest,omitempty"`
	Typegen7EmailToEmailsDeliverySettingsRequest               *EmailToEmailsDeliverySettingsRequest              `json:"typegen_7_EmailToEmailsDeliverySettingsRequest,omitempty"`
	Typegen8EmailToUsersDeliverySettingsRequest                *EmailToUsersDeliverySettingsRequest               `json:"typegen_8_EmailToUsersDeliverySettingsRequest,omitempty"`
	Typegen9MembershipTriggerRequest                           *MembershipTriggerRequest                          `json:"typegen_9_MembershipTriggerRequest,omitempty"`
	Typegen10SchemaTriggerRequest                              *SchemaTriggerRequest                              `json:"typegen_10_SchemaTriggerRequest,omitempty"`
	Typegen11FilesTriggerRequest                               *FilesTriggerRequest                               `json:"typegen_11_FilesTriggerRequest,omitempty"`
	Typegen12PaymentTriggerRequest                             *PaymentTriggerRequest                             `json:"typegen_12_PaymentTriggerRequest,omitempty"`
	Typegen15MongoDbConnectionStringDatabaseIntegrationRequest *MongoDbConnectionStringDatabaseIntegrationRequest `json:"typegen_15_MongoDbConnectionStringDatabaseIntegrationRequest,omitempty"`
	Typegen16MongoDbAtlasFlexManagedDatabaseIntegrationRequest *MongoDbAtlasFlexManagedDatabaseIntegrationRequest `json:"typegen_16_MongoDbAtlasFlexManagedDatabaseIntegrationRequest,omitempty"`
	Typegen16GoogleDriveFilesIntegrationRequest                *GoogleDriveFilesIntegrationRequest                `json:"typegen_16_GoogleDriveFilesIntegrationRequest,omitempty"`
	Typegen17FtpFilesIntegrationRequest                        *FtpFilesIntegrationRequest                        `json:"typegen_17_FtpFilesIntegrationRequest,omitempty"`
	Typegen18DropBoxFilesIntegrationRequest                    *DropBoxFilesIntegrationRequest                    `json:"typegen_18_DropBoxFilesIntegrationRequest,omitempty"`
	Typegen19AppleICloudFilesIntegrationRequest                *AppleICloudFilesIntegrationRequest                `json:"typegen_19_AppleICloudFilesIntegrationRequest,omitempty"`
	Typegen20AwsS3FilesIntegrationRequest                      *AwsS3FilesIntegrationRequest                      `json:"typegen_20_AwsS3FilesIntegrationRequest,omitempty"`
	Typegen21GoogleCloudFilesIntegrationRequest                *GoogleCloudFilesIntegrationRequest                `json:"typegen_21_GoogleCloudFilesIntegrationRequest,omitempty"`
	Typegen22AzureBlobFilesIntegrationRequest                  *AzureBlobFilesIntegrationRequest                  `json:"typegen_22_AzureBlobFilesIntegrationRequest,omitempty"`
	Typegen23LocalFilesIntegrationRequest                      *LocalFilesIntegrationRequest                      `json:"typegen_23_LocalFilesIntegrationRequest,omitempty"`
	Typegen24AmqpLoggingIntegrationRequest                     *AmqpLoggingIntegrationRequest                     `json:"typegen_24_AmqpLoggingIntegrationRequest,omitempty"`
	Typegen25AwsKinesisLoggingIntegrationRequest               *AwsKinesisLoggingIntegrationRequest               `json:"typegen_25_AwsKinesisLoggingIntegrationRequest,omitempty"`
	Typegen26AwsS3LoggingIntegrationRequest                    *AwsS3LoggingIntegrationRequest                    `json:"typegen_26_AwsS3LoggingIntegrationRequest,omitempty"`
	Typegen28NewRelicLoggingIntegrationRequest                 *NewRelicLoggingIntegrationRequest                 `json:"typegen_28_NewRelicLoggingIntegrationRequest,omitempty"`
	Typegen30MongoDbLoggingIntegrationRequest                  *MongoDbLoggingIntegrationRequest                  `json:"typegen_30_MongoDbLoggingIntegrationRequest,omitempty"`
	Typegen31KafkaLoggingIntegrationRequest                    *KafkaLoggingIntegrationRequest                    `json:"typegen_31_KafkaLoggingIntegrationRequest,omitempty"`
	Typegen32PrometheusLoggingIntegrationRequest               *PrometheusLoggingIntegrationRequest               `json:"typegen_32_PrometheusLoggingIntegrationRequest,omitempty"`
	Typegen33DataDogLoggingIntegrationRequest                  *DataDogLoggingIntegrationRequest                  `json:"typegen_33_DataDogLoggingIntegrationRequest,omitempty"`
	Typegen34InternalKafkaLoggingIntegrationRequest            *InternalKafkaLoggingIntegrationRequest            `json:"typegen_34_InternalKafkaLoggingIntegrationRequest,omitempty"`
	Typegen35ElasticSearchLoggingIntegrationRequest            *ElasticSearchLoggingIntegrationRequest            `json:"typegen_35_ElasticSearchLoggingIntegrationRequest,omitempty"`
	Typegen37SplunkLoggingIntegrationRequest                   *SplunkLoggingIntegrationRequest                   `json:"typegen_37_SplunkLoggingIntegrationRequest,omitempty"`
	Typegen38AzureOtelLoggingIntegrationRequest                *AzureOtelLoggingIntegrationRequest                `json:"typegen_38_AzureOtelLoggingIntegrationRequest,omitempty"`
	Typegen39KibanaLoggingIntegrationRequest                   *KibanaLoggingIntegrationRequest                   `json:"typegen_39_KibanaLoggingIntegrationRequest,omitempty"`
	Typegen40LocalFileLoggingIntegrationRequest                *LocalFileLoggingIntegrationRequest                `json:"typegen_40_LocalFileLoggingIntegrationRequest,omitempty"`
	Typegen41OktaMembershipIntegrationRequest                  *OktaMembershipIntegrationRequest                  `json:"typegen_41_OktaMembershipIntegrationRequest,omitempty"`
	Typegen42XMembershipIntegrationRequest                     *XMembershipIntegrationRequest                     `json:"typegen_42_XMembershipIntegrationRequest,omitempty"`
	Typegen43GoogleMembershipIntegrationRequest                *GoogleMembershipIntegrationRequest                `json:"typegen_43_GoogleMembershipIntegrationRequest,omitempty"`
	Typegen44MicrosoftMembershipIntegrationRequest             *MicrosoftMembershipIntegrationRequest             `json:"typegen_44_MicrosoftMembershipIntegrationRequest,omitempty"`
	Typegen45GitHubMembershipIntegrationRequest                *GitHubMembershipIntegrationRequest                `json:"typegen_45_GitHubMembershipIntegrationRequest,omitempty"`
	Typegen46MetaMembershipIntegrationRequest                  *MetaMembershipIntegrationRequest                  `json:"typegen_46_MetaMembershipIntegrationRequest,omitempty"`
	Typegen47AppleMembershipIntegrationRequest                 *AppleMembershipIntegrationRequest                 `json:"typegen_47_AppleMembershipIntegrationRequest,omitempty"`
	Typegen48LemonSqueezyPaymentIntegrationRequest             *LemonSqueezyPaymentIntegrationRequest             `json:"typegen_48_LemonSqueezyPaymentIntegrationRequest,omitempty"`
	Typegen49AdyenPaymentIntegrationRequest                    *AdyenPaymentIntegrationRequest                    `json:"typegen_49_AdyenPaymentIntegrationRequest,omitempty"`
	Typegen50MolliePaymentIntegrationRequest                   *MolliePaymentIntegrationRequest                   `json:"typegen_50_MolliePaymentIntegrationRequest,omitempty"`
	Typegen51PaddlePaymentIntegrationRequest                   *PaddlePaymentIntegrationRequest                   `json:"typegen_51_PaddlePaymentIntegrationRequest,omitempty"`
	Typegen52PayPalPaymentIntegrationRequest                   *PayPalPaymentIntegrationRequest                   `json:"typegen_52_PayPalPaymentIntegrationRequest,omitempty"`
	Typegen53StripePaymentIntegrationRequest                   *StripePaymentIntegrationRequest                   `json:"typegen_53_StripePaymentIntegrationRequest,omitempty"`
	Typegen54AppleInAppPaymentIntegrationRequest               *AppleInAppPaymentIntegrationRequest               `json:"typegen_54_AppleInAppPaymentIntegrationRequest,omitempty"`
	Typegen55GoogleInAppPaymentIntegrationRequest              *GoogleInAppPaymentIntegrationRequest              `json:"typegen_55_GoogleInAppPaymentIntegrationRequest,omitempty"`
	Typegen285MontonioPaymentIntegrationRequest                *MontonioPaymentIntegrationRequest                 `json:"typegen_285_MontonioPaymentIntegrationRequest,omitempty"`
	Typegen295NeopayPaymentIntegrationRequest                  *NeopayPaymentIntegrationRequest                   `json:"typegen_295_NeopayPaymentIntegrationRequest,omitempty"`
	Typegen287ShopifyPaymentIntegrationRequest                 *ShopifyPaymentIntegrationRequest                  `json:"typegen_287_ShopifyPaymentIntegrationRequest,omitempty"`
	Typegen288WooCommercePaymentIntegrationRequest             *WooCommercePaymentIntegrationRequest              `json:"typegen_288_WooCommercePaymentIntegrationRequest,omitempty"`
	Typegen289MagentoPaymentIntegrationRequest                 *MagentoPaymentIntegrationRequest                  `json:"typegen_289_MagentoPaymentIntegrationRequest,omitempty"`
	Typegen290BraintreePaymentIntegrationRequest               *BraintreePaymentIntegrationRequest                `json:"typegen_290_BraintreePaymentIntegrationRequest,omitempty"`
	Typegen291AuthorizeNetPaymentIntegrationRequest            *AuthorizeNetPaymentIntegrationRequest             `json:"typegen_291_AuthorizeNetPaymentIntegrationRequest,omitempty"`
	Typegen292CheckOutComPaymentIntegrationRequest             *CheckOutComPaymentIntegrationRequest              `json:"typegen_292_CheckOutComPaymentIntegrationRequest,omitempty"`
	Typegen293WorldpayPaymentIntegrationRequest                *WorldpayPaymentIntegrationRequest                 `json:"typegen_293_WorldpayPaymentIntegrationRequest,omitempty"`
	Typegen56EdgeWebPushIntegrationRequest                     *EdgeWebPushIntegrationRequest                     `json:"typegen_56_EdgeWebPushIntegrationRequest,omitempty"`
	Typegen57ChromePluginPushIntegrationRequest                *ChromePluginPushIntegrationRequest                `json:"typegen_57_ChromePluginPushIntegrationRequest,omitempty"`
	Typegen58SafariPushIntegrationRequest                      *SafariPushIntegrationRequest                      `json:"typegen_58_SafariPushIntegrationRequest,omitempty"`
	Typegen59ChromeWebPushIntegrationRequest                   *ChromeWebPushIntegrationRequest                   `json:"typegen_59_ChromeWebPushIntegrationRequest,omitempty"`
	Typegen60FirefoxWebPushIntegrationRequest                  *FirefoxWebPushIntegrationRequest                  `json:"typegen_60_FirefoxWebPushIntegrationRequest,omitempty"`
	Typegen61AndroidFirebasePushIntegrationRequest             *AndroidFirebasePushIntegrationRequest             `json:"typegen_61_AndroidFirebasePushIntegrationRequest,omitempty"`
	Typegen62AppleApnsPushIntegrationRequest                   *AppleApnsPushIntegrationRequest                   `json:"typegen_62_AppleApnsPushIntegrationRequest,omitempty"`
	Typegen298FakePushIntegrationRequest                       *FakePushIntegrationRequest                        `json:"typegen_298_FakePushIntegrationRequest,omitempty"`
	Typegen299BirdSmsIntegrationRequest                        *BirdSmsIntegrationRequest                         `json:"typegen_299_BirdSmsIntegrationRequest,omitempty"`
	Typegen300PlivoSmsIntegrationRequest                       *PlivoSmsIntegrationRequest                        `json:"typegen_300_PlivoSmsIntegrationRequest,omitempty"`
	Typegen301SinchSmsIntegrationRequest                       *SinchSmsIntegrationRequest                        `json:"typegen_301_SinchSmsIntegrationRequest,omitempty"`
	Typegen302TelesignSmsIntegrationRequest                    *TelesignSmsIntegrationRequest                     `json:"typegen_302_TelesignSmsIntegrationRequest,omitempty"`
	Typegen303TelnyxSmsIntegrationRequest                      *TelnyxSmsIntegrationRequest                       `json:"typegen_303_TelnyxSmsIntegrationRequest,omitempty"`
	Typegen304TwilioSmsIntegrationRequest                      *TwilioSmsIntegrationRequest                       `json:"typegen_304_TwilioSmsIntegrationRequest,omitempty"`
	Typegen305VonageSmsIntegrationRequest                      *VonageSmsIntegrationRequest                       `json:"typegen_305_VonageSmsIntegrationRequest,omitempty"`
	Typegen306FakeSmsIntegrationRequest                        *FakeSmsIntegrationRequest                         `json:"typegen_306_FakeSmsIntegrationRequest,omitempty"`
	Typegen65AwsLambdaCodeIntegrationRequest                   *AwsLambdaCodeIntegrationRequest                   `json:"typegen_65_AwsLambdaCodeIntegrationRequest,omitempty"`
	Typegen66AzureFunctionsCodeIntegrationRequest              *AzureFunctionsCodeIntegrationRequest              `json:"typegen_66_AzureFunctionsCodeIntegrationRequest,omitempty"`
	Typegen67GoogleCloudFunctionsCodeIntegrationRequest        *GoogleCloudFunctionsCodeIntegrationRequest        `json:"typegen_67_GoogleCloudFunctionsCodeIntegrationRequest,omitempty"`
	Typegen68OllamaLlmIntegrationRequest                       *OllamaLlmIntegrationRequest                       `json:"typegen_68_OllamaLlmIntegrationRequest,omitempty"`
	Typegen69OpenRouterLlmIntegrationRequest                   *OpenRouterLlmIntegrationRequest                   `json:"typegen_69_OpenRouterLlmIntegrationRequest,omitempty"`
	Typegen70MistralLlmIntegrationRequest                      *MistralLlmIntegrationRequest                      `json:"typegen_70_MistralLlmIntegrationRequest,omitempty"`
	Typegen71GrokLlmIntegrationRequest                         *GrokLlmIntegrationRequest                         `json:"typegen_71_GrokLlmIntegrationRequest,omitempty"`
	Typegen72GroqLlmIntegrationRequest                         *GroqLlmIntegrationRequest                         `json:"typegen_72_GroqLlmIntegrationRequest,omitempty"`
	Typegen73GoogleLlmIntegrationRequest                       *GoogleLlmIntegrationRequest                       `json:"typegen_73_GoogleLlmIntegrationRequest,omitempty"`
	Typegen74AnthropicLlmIntegrationRequest                    *AnthropicLlmIntegrationRequest                    `json:"typegen_74_AnthropicLlmIntegrationRequest,omitempty"`
	Typegen75OpenAiLlmIntegrationRequest                       *OpenAiLlmIntegrationRequest                       `json:"typegen_75_OpenAiLlmIntegrationRequest,omitempty"`
	Typegen76PlaywrightMcpIntegrationRequest                   *PlaywrightMcpIntegrationRequest                   `json:"typegen_76_PlaywrightMcpIntegrationRequest,omitempty"`
	Typegen77MongoDbMcpIntegrationRequest                      *MongoDbMcpIntegrationRequest                      `json:"typegen_77_MongoDbMcpIntegrationRequest,omitempty"`
	Typegen78GitHubMcpIntegrationRequest                       *GitHubMcpIntegrationRequest                       `json:"typegen_78_GitHubMcpIntegrationRequest,omitempty"`
	Typegen79StripeMcpIntegrationRequest                       *StripeMcpIntegrationRequest                       `json:"typegen_79_StripeMcpIntegrationRequest,omitempty"`
	Typegen80BraveSearchMcpIntegrationRequest                  *BraveSearchMcpIntegrationRequest                  `json:"typegen_80_BraveSearchMcpIntegrationRequest,omitempty"`
	Typegen81ObsidianMcpIntegrationRequest                     *ObsidianMcpIntegrationRequest                     `json:"typegen_81_ObsidianMcpIntegrationRequest,omitempty"`
	Typegen82EmailTemplateDto                                  *EmailTemplateDto                                  `json:"typegen_82_EmailTemplateDto,omitempty"`
	Typegen83PushTemplateDto                                   *PushTemplateDto                                   `json:"typegen_83_PushTemplateDto,omitempty"`
	Typegen84SmsTemplateDto                                    *SmsTemplateDto                                    `json:"typegen_84_SmsTemplateDto,omitempty"`
	Typegen85SystemEmailTemplateDto                            *SystemEmailTemplateDto                            `json:"typegen_85_SystemEmailTemplateDto,omitempty"`
	Typegen86TriggerActionEmailDto                             *TriggerActionEmailDto                             `json:"typegen_86_TriggerActionEmailDto,omitempty"`
	Typegen87TriggerActionPushDto                              *TriggerActionPushDto                              `json:"typegen_87_TriggerActionPushDto,omitempty"`
	Typegen88TriggerActionCodeDto                              *TriggerActionCodeDto                              `json:"typegen_88_TriggerActionCodeDto,omitempty"`
	Typegen89TriggerActionWebhookDto                           *TriggerActionWebhookDto                           `json:"typegen_89_TriggerActionWebhookDto,omitempty"`
	Typegen236TriggerActionSmsDto                              *TriggerActionSmsDto                               `json:"typegen_236_TriggerActionSmsDto,omitempty"`
	Typegen237TriggerActionSseDto                              *TriggerActionSseDto                               `json:"typegen_237_TriggerActionSseDto,omitempty"`
	Typegen238TriggerActionMarketplaceDto                      *TriggerActionMarketplaceDto                       `json:"typegen_238_TriggerActionMarketplaceDto,omitempty"`
	Typegen308TriggerActionWorkflowDto                         *TriggerActionWorkflowDto                          `json:"typegen_308_TriggerActionWorkflowDto,omitempty"`
	Typegen239SseDeliverySettingsDto                           *SseDeliverySettingsDto                            `json:"typegen_239_SseDeliverySettingsDto,omitempty"`
	Typegen240GetTriggers                                      *GetTriggers                                       `json:"typegen_240_GetTriggers,omitempty"`
	Typegen241GetTriggersResponse                              *GetTriggersResponse                               `json:"typegen_241_GetTriggersResponse,omitempty"`
	Typegen90EmailToAllUsersDeliverySettingsDto                *EmailToAllUsersDeliverySettingsDto                `json:"typegen_90_EmailToAllUsersDeliverySettingsDto,omitempty"`
	Typegen91EmailToAccountUsersDeliverySettingsDto            *EmailToAccountUsersDeliverySettingsDto            `json:"typegen_91_EmailToAccountUsersDeliverySettingsDto,omitempty"`
	Typegen92EmailToUsersDeliverySettingsDto                   *EmailToUsersDeliverySettingsDto                   `json:"typegen_92_EmailToUsersDeliverySettingsDto,omitempty"`
	Typegen93EmailToEmailAddressesDeliverySettingsDto          *EmailToEmailAddressesDeliverySettingsDto          `json:"typegen_93_EmailToEmailAddressesDeliverySettingsDto,omitempty"`
	Typegen94EmailToCollectionRecordsDeliverySettingsDto       *EmailToCollectionRecordsDeliverySettingsDto       `json:"typegen_94_EmailToCollectionRecordsDeliverySettingsDto,omitempty"`
	Typegen95PushToAllUsersDeliverySettingsDto                 *PushToAllUsersDeliverySettingsDto                 `json:"typegen_95_PushToAllUsersDeliverySettingsDto,omitempty"`
	Typegen96PushToUsersDeliverySettingsDto                    *PushToUsersDeliverySettingsDto                    `json:"typegen_96_PushToUsersDeliverySettingsDto,omitempty"`
	Typegen229PushToAccountUsersDeliverySettingsDto            *PushToAccountUsersDeliverySettingsDto             `json:"typegen_229_PushToAccountUsersDeliverySettingsDto,omitempty"`
	Typegen97PushToCollectionRecordsDeliverySettingsDto        *PushToCollectionRecordsDeliverySettingsDto        `json:"typegen_97_PushToCollectionRecordsDeliverySettingsDto,omitempty"`
	Typegen98PushToDevicesDeliverySettingsDto                  *PushToDevicesDeliverySettingsDto                  `json:"typegen_98_PushToDevicesDeliverySettingsDto,omitempty"`
	Typegen99SmsToAllUsersDeliverySettingsDto                  *SmsToAllUsersDeliverySettingsDto                  `json:"typegen_99_SmsToAllUsersDeliverySettingsDto,omitempty"`
	Typegen100SmsToUsersDeliverySettingsDto                    *SmsToUsersDeliverySettingsDto                     `json:"typegen_100_SmsToUsersDeliverySettingsDto,omitempty"`
	Typegen249SmsToAccountUsersDeliverySettingsDto             *SmsToAccountUsersDeliverySettingsDto              `json:"typegen_249_SmsToAccountUsersDeliverySettingsDto,omitempty"`
	Typegen101SmsToCollectionRecordsDeliverySettingsDto        *SmsToCollectionRecordsDeliverySettingsDto         `json:"typegen_101_SmsToCollectionRecordsDeliverySettingsDto,omitempty"`
	Typegen102SmsToPhoneNumbersDeliverySettingsDto             *SmsToPhoneNumbersDeliverySettingsDto              `json:"typegen_102_SmsToPhoneNumbersDeliverySettingsDto,omitempty"`
	Typegen318EmailToTriggerSubjectDeliverySettingsDto         *EmailToTriggerSubjectDeliverySettingsDto          `json:"typegen_318_EmailToTriggerSubjectDeliverySettingsDto,omitempty"`
	Typegen319PushToTriggerSubjectDeliverySettingsDto          *PushToTriggerSubjectDeliverySettingsDto           `json:"typegen_319_PushToTriggerSubjectDeliverySettingsDto,omitempty"`
	Typegen320SmsToTriggerSubjectDeliverySettingsDto           *SmsToTriggerSubjectDeliverySettingsDto            `json:"typegen_320_SmsToTriggerSubjectDeliverySettingsDto,omitempty"`
	Typegen103OpenAiLlmIntegrationDto                          *OpenAiLlmIntegrationDto                           `json:"typegen_103_OpenAiLlmIntegrationDto,omitempty"`
	Typegen104AnthropicLlmIntegrationDto                       *AnthropicLlmIntegrationDto                        `json:"typegen_104_AnthropicLlmIntegrationDto,omitempty"`
	Typegen105OllamaLlmIntegrationDto                          *OllamaLlmIntegrationDto                           `json:"typegen_105_OllamaLlmIntegrationDto,omitempty"`
	Typegen106GroqLlmIntegrationDto                            *GroqLlmIntegrationDto                             `json:"typegen_106_GroqLlmIntegrationDto,omitempty"`
	Typegen107GoogleLlmIntegrationDto                          *GoogleLlmIntegrationDto                           `json:"typegen_107_GoogleLlmIntegrationDto,omitempty"`
	Typegen108MistralLlmIntegrationDto                         *MistralLlmIntegrationDto                          `json:"typegen_108_MistralLlmIntegrationDto,omitempty"`
	Typegen109OpenRouterLlmIntegrationDto                      *OpenRouterLlmIntegrationDto                       `json:"typegen_109_OpenRouterLlmIntegrationDto,omitempty"`
	Typegen110GrokLlmIntegrationDto                            *GrokLlmIntegrationDto                             `json:"typegen_110_GrokLlmIntegrationDto,omitempty"`
	Typegen111DockerMcpIntegrationDto                          *DockerMcpIntegrationDto                           `json:"typegen_111_DockerMcpIntegrationDto,omitempty"`
	Typegen112GoogleCalendarMcpIntegrationDto                  *GoogleCalendarMcpIntegrationDto                   `json:"typegen_112_GoogleCalendarMcpIntegrationDto,omitempty"`
	Typegen113ObsidianMcpIntegrationDto                        *ObsidianMcpIntegrationDto                         `json:"typegen_113_ObsidianMcpIntegrationDto,omitempty"`
	Typegen114AwsLambdaKeylessCodeIntegrationDto               *AwsLambdaKeylessCodeIntegrationDto                `json:"typegen_114_AwsLambdaKeylessCodeIntegrationDto,omitempty"`
	Typegen321AwsLambdaCrossAccountRoleCodeIntegrationDto      *AwsLambdaCrossAccountRoleCodeIntegrationDto       `json:"typegen_321_AwsLambdaCrossAccountRoleCodeIntegrationDto,omitempty"`
	Typegen115AwsLambdaIamCodeIntegrationDto                   *AwsLambdaIamCodeIntegrationDto                    `json:"typegen_115_AwsLambdaIamCodeIntegrationDto,omitempty"`
	Typegen116AzureFunctionsCodeIntegrationDto                 *AzureFunctionsCodeIntegrationDto                  `json:"typegen_116_AzureFunctionsCodeIntegrationDto,omitempty"`
	Typegen118GoogleCloudFunctionsCodeIntegrationDto           *GoogleCloudFunctionsCodeIntegrationDto            `json:"typegen_118_GoogleCloudFunctionsCodeIntegrationDto,omitempty"`
	Typegen120AdyenPaymentIntegrationDto                       *AdyenPaymentIntegrationDto                        `json:"typegen_120_AdyenPaymentIntegrationDto,omitempty"`
	Typegen121AppleInAppPaymentIntegrationDto                  *AppleInAppPaymentIntegrationDto                   `json:"typegen_121_AppleInAppPaymentIntegrationDto,omitempty"`
	Typegen122GoogleInAppPaymentIntegrationDto                 *GoogleInAppPaymentIntegrationDto                  `json:"typegen_122_GoogleInAppPaymentIntegrationDto,omitempty"`
	Typegen123LemonSqueezyPaymentIntegrationDto                *LemonSqueezyPaymentIntegrationDto                 `json:"typegen_123_LemonSqueezyPaymentIntegrationDto,omitempty"`
	Typegen124MolliePaymentIntegrationDto                      *MolliePaymentIntegrationDto                       `json:"typegen_124_MolliePaymentIntegrationDto,omitempty"`
	Typegen125PaddlePaymentIntegrationDto                      *PaddlePaymentIntegrationDto                       `json:"typegen_125_PaddlePaymentIntegrationDto,omitempty"`
	Typegen126PayPalPaymentIntegrationDto                      *PayPalPaymentIntegrationDto                       `json:"typegen_126_PayPalPaymentIntegrationDto,omitempty"`
	Typegen127StripePaymentIntegrationDto                      *StripePaymentIntegrationDto                       `json:"typegen_127_StripePaymentIntegrationDto,omitempty"`
	Typegen184ShopifyPaymentIntegrationDto                     *ShopifyPaymentIntegrationDto                      `json:"typegen_184_ShopifyPaymentIntegrationDto,omitempty"`
	Typegen185WooCommercePaymentIntegrationDto                 *WooCommercePaymentIntegrationDto                  `json:"typegen_185_WooCommercePaymentIntegrationDto,omitempty"`
	Typegen186MagentoPaymentIntegrationDto                     *MagentoPaymentIntegrationDto                      `json:"typegen_186_MagentoPaymentIntegrationDto,omitempty"`
	Typegen187BraintreePaymentIntegrationDto                   *BraintreePaymentIntegrationDto                    `json:"typegen_187_BraintreePaymentIntegrationDto,omitempty"`
	Typegen188AuthorizeNetPaymentIntegrationDto                *AuthorizeNetPaymentIntegrationDto                 `json:"typegen_188_AuthorizeNetPaymentIntegrationDto,omitempty"`
	Typegen189CheckOutComPaymentIntegrationDto                 *CheckOutComPaymentIntegrationDto                  `json:"typegen_189_CheckOutComPaymentIntegrationDto,omitempty"`
	Typegen190WorldpayPaymentIntegrationDto                    *WorldpayPaymentIntegrationDto                     `json:"typegen_190_WorldpayPaymentIntegrationDto,omitempty"`
	Typegen286MontonioPaymentIntegrationDto                    *MontonioPaymentIntegrationDto                     `json:"typegen_286_MontonioPaymentIntegrationDto,omitempty"`
	Typegen296NeopayPaymentIntegrationDto                      *NeopayPaymentIntegrationDto                       `json:"typegen_296_NeopayPaymentIntegrationDto,omitempty"`
	Typegen294PaymentOrderEventDto                             *PaymentOrderEventDto                              `json:"typegen_294_PaymentOrderEventDto,omitempty"`
	Typegen128AppleSignInMembershipIntegrationDto              *AppleSignInMembershipIntegrationDto               `json:"typegen_128_AppleSignInMembershipIntegrationDto,omitempty"`
	Typegen129GitHubMembershipIntegrationDto                   *GitHubMembershipIntegrationDto                    `json:"typegen_129_GitHubMembershipIntegrationDto,omitempty"`
	Typegen130GoogleMembershipIntegrationDto                   *GoogleMembershipIntegrationDto                    `json:"typegen_130_GoogleMembershipIntegrationDto,omitempty"`
	Typegen131MetaMembershipIntegrationDto                     *MetaMembershipIntegrationDto                      `json:"typegen_131_MetaMembershipIntegrationDto,omitempty"`
	Typegen132MicrosoftMembershipIntegrationDto                *MicrosoftMembershipIntegrationDto                 `json:"typegen_132_MicrosoftMembershipIntegrationDto,omitempty"`
	Typegen133OktaMembershipIntegrationDto                     *OktaMembershipIntegrationDto                      `json:"typegen_133_OktaMembershipIntegrationDto,omitempty"`
	Typegen134XMembershipIntegrationDto                        *XMembershipIntegrationDto                         `json:"typegen_134_XMembershipIntegrationDto,omitempty"`
	Typegen135AmqpLoggingIntegrationDto                        *AmqpLoggingIntegrationDto                         `json:"typegen_135_AmqpLoggingIntegrationDto,omitempty"`
	Typegen136AwsKinesisLoggingIntegrationDto                  *AwsKinesisLoggingIntegrationDto                   `json:"typegen_136_AwsKinesisLoggingIntegrationDto,omitempty"`
	Typegen137AwsS3CrossAccountRoleLoggingIntegrationDto       *AwsS3CrossAccountRoleLoggingIntegrationDto        `json:"typegen_137_AwsS3CrossAccountRoleLoggingIntegrationDto,omitempty"`
	Typegen138AwsS3IamLoggingIntegrationDto                    *AwsS3IamLoggingIntegrationDto                     `json:"typegen_138_AwsS3IamLoggingIntegrationDto,omitempty"`
	Typegen139AzureOtelLoggingIntegrationDto                   *AzureOtelLoggingIntegrationDto                    `json:"typegen_139_AzureOtelLoggingIntegrationDto,omitempty"`
	Typegen140DataDogLoggingIntegrationDto                     *DataDogLoggingIntegrationDto                      `json:"typegen_140_DataDogLoggingIntegrationDto,omitempty"`
	Typegen141ElasticSearchLoggingIntegrationDto               *ElasticSearchLoggingIntegrationDto                `json:"typegen_141_ElasticSearchLoggingIntegrationDto,omitempty"`
	Typegen142InternalKafkaLoggingIntegrationDto               *InternalKafkaLoggingIntegrationDto                `json:"typegen_142_InternalKafkaLoggingIntegrationDto,omitempty"`
	Typegen143KafkaLoggingIntegrationDto                       *KafkaLoggingIntegrationDto                        `json:"typegen_143_KafkaLoggingIntegrationDto,omitempty"`
	Typegen144KibanaLoggingIntegrationDto                      *KibanaLoggingIntegrationDto                       `json:"typegen_144_KibanaLoggingIntegrationDto,omitempty"`
	Typegen145LocalFileLoggingIntegrationDto                   *LocalFileLoggingIntegrationDto                    `json:"typegen_145_LocalFileLoggingIntegrationDto,omitempty"`
	Typegen147MongoDbLoggingIntegrationDto                     *MongoDbLoggingIntegrationDto                      `json:"typegen_147_MongoDbLoggingIntegrationDto,omitempty"`
	Typegen148NewRelicLoggingIntegrationDto                    *NewRelicLoggingIntegrationDto                     `json:"typegen_148_NewRelicLoggingIntegrationDto,omitempty"`
	Typegen149PrometheusLoggingIntegrationDto                  *PrometheusLoggingIntegrationDto                   `json:"typegen_149_PrometheusLoggingIntegrationDto,omitempty"`
	Typegen150SplunkLoggingIntegrationDto                      *SplunkLoggingIntegrationDto                       `json:"typegen_150_SplunkLoggingIntegrationDto,omitempty"`
	Typegen153AppleICloudFilesIntegrationDto                   *AppleICloudFilesIntegrationDto                    `json:"typegen_153_AppleICloudFilesIntegrationDto,omitempty"`
	Typegen154AwsS3KeylessFilesIntegrationDto                  *AwsS3KeylessFilesIntegrationDto                   `json:"typegen_154_AwsS3KeylessFilesIntegrationDto,omitempty"`
	Typegen322AwsS3CrossAccountRoleFilesIntegrationDto         *AwsS3CrossAccountRoleFilesIntegrationDto          `json:"typegen_322_AwsS3CrossAccountRoleFilesIntegrationDto,omitempty"`
	Typegen155AwsS3IamFilesIntegrationDto                      *AwsS3IamFilesIntegrationDto                       `json:"typegen_155_AwsS3IamFilesIntegrationDto,omitempty"`
	Typegen156AzureBlobFilesIntegrationDto                     *AzureBlobFilesIntegrationDto                      `json:"typegen_156_AzureBlobFilesIntegrationDto,omitempty"`
	Typegen157DropBoxFilesIntegrationDto                       *DropBoxFilesIntegrationDto                        `json:"typegen_157_DropBoxFilesIntegrationDto,omitempty"`
	Typegen158FtpFilesIntegrationDto                           *FtpFilesIntegrationDto                            `json:"typegen_158_FtpFilesIntegrationDto,omitempty"`
	Typegen159GoogleCloudFilesIntegrationDto                   *GoogleCloudFilesIntegrationDto                    `json:"typegen_159_GoogleCloudFilesIntegrationDto,omitempty"`
	Typegen160GoogleDriveFilesIntegrationDto                   *GoogleDriveFilesIntegrationDto                    `json:"typegen_160_GoogleDriveFilesIntegrationDto,omitempty"`
	Typegen161LocalFilesIntegrationDto                         *LocalFilesIntegrationDto                          `json:"typegen_161_LocalFilesIntegrationDto,omitempty"`
	Typegen164MongoDbConnectionStringIntegrationDto            *MongoDbConnectionStringIntegrationDto             `json:"typegen_164_MongoDbConnectionStringIntegrationDto,omitempty"`
	Typegen165MongoDbAtlasFlexManagedIntegrationDto            *MongoDbAtlasFlexManagedIntegrationDto             `json:"typegen_165_MongoDbAtlasFlexManagedIntegrationDto,omitempty"`
	Typegen165BirdSmsIntegrationDto                            *BirdSmsIntegrationDto                             `json:"typegen_165_BirdSmsIntegrationDto,omitempty"`
	Typegen166PlivoSmsIntegrationDto                           *PlivoSmsIntegrationDto                            `json:"typegen_166_PlivoSmsIntegrationDto,omitempty"`
	Typegen167SinchSmsIntegrationDto                           *SinchSmsIntegrationDto                            `json:"typegen_167_SinchSmsIntegrationDto,omitempty"`
	Typegen168TelesignSmsIntegrationDto                        *TelesignSmsIntegrationDto                         `json:"typegen_168_TelesignSmsIntegrationDto,omitempty"`
	Typegen169TelnyxSmsIntegrationDto                          *TelnyxSmsIntegrationDto                           `json:"typegen_169_TelnyxSmsIntegrationDto,omitempty"`
	Typegen170TwilioSmsIntegrationDto                          *TwilioSmsIntegrationDto                           `json:"typegen_170_TwilioSmsIntegrationDto,omitempty"`
	Typegen171VonageSmsIntegrationDto                          *VonageSmsIntegrationDto                           `json:"typegen_171_VonageSmsIntegrationDto,omitempty"`
	Typegen246FakeSmsIntegrationDto                            *FakeSmsIntegrationDto                             `json:"typegen_246_FakeSmsIntegrationDto,omitempty"`
	Typegen172AndroidFirebasePushIntegrationDto                *AndroidFirebasePushIntegrationDto                 `json:"typegen_172_AndroidFirebasePushIntegrationDto,omitempty"`
	Typegen173AppleApnsPushIntegrationDto                      *AppleApnsPushIntegrationDto                       `json:"typegen_173_AppleApnsPushIntegrationDto,omitempty"`
	Typegen174ChromePluginPushIntegrationDto                   *ChromePluginPushIntegrationDto                    `json:"typegen_174_ChromePluginPushIntegrationDto,omitempty"`
	Typegen175ChromeWebPushIntegrationDto                      *ChromeWebPushIntegrationDto                       `json:"typegen_175_ChromeWebPushIntegrationDto,omitempty"`
	Typegen176EdgeWebPushIntegrationDto                        *EdgeWebPushIntegrationDto                         `json:"typegen_176_EdgeWebPushIntegrationDto,omitempty"`
	Typegen177FirefoxWebPushIntegrationDto                     *FirefoxWebPushIntegrationDto                      `json:"typegen_177_FirefoxWebPushIntegrationDto,omitempty"`
	Typegen178SafariPushIntegrationDto                         *SafariPushIntegrationDto                          `json:"typegen_178_SafariPushIntegrationDto,omitempty"`
	Typegen247FakePushIntegrationDto                           *FakePushIntegrationDto                            `json:"typegen_247_FakePushIntegrationDto,omitempty"`
	Typegen179AwsKeylessEmailIntegrationDto                    *AwsKeylessEmailIntegrationDto                     `json:"typegen_179_AwsKeylessEmailIntegrationDto,omitempty"`
	Typegen323AwsCrossAccountRoleEmailIntegrationDto           *AwsCrossAccountRoleEmailIntegrationDto            `json:"typegen_323_AwsCrossAccountRoleEmailIntegrationDto,omitempty"`
	Typegen180AwsIamEmailIntegrationDto                        *AwsIamEmailIntegrationDto                         `json:"typegen_180_AwsIamEmailIntegrationDto,omitempty"`
	Typegen181MailGunEmailIntegrationDto                       *MailGunEmailIntegrationDto                        `json:"typegen_181_MailGunEmailIntegrationDto,omitempty"`
	Typegen182SendGridEmailIntegrationDto                      *SendGridEmailIntegrationDto                       `json:"typegen_182_SendGridEmailIntegrationDto,omitempty"`
	Typegen183SmtpEmailIntegrationDto                          *SmtpEmailIntegrationDto                           `json:"typegen_183_SmtpEmailIntegrationDto,omitempty"`
	Typegen307AzureCommunicationEmailIntegrationDto            *AzureCommunicationEmailIntegrationDto             `json:"typegen_307_AzureCommunicationEmailIntegrationDto,omitempty"`
	Typegen248FakeEmailIntegrationDto                          *FakeEmailIntegrationDto                           `json:"typegen_248_FakeEmailIntegrationDto,omitempty"`
	Typegen192WebhookIntegrationDto                            *WebhookIntegrationDto                             `json:"typegen_192_WebhookIntegrationDto,omitempty"`
	Typegen193WebhookDestinationDto                            *WebhookDestinationDto                             `json:"typegen_193_WebhookDestinationDto,omitempty"`
	Typegen194SchedulerTaskDto                                 *SchedulerTaskDto                                  `json:"typegen_194_SchedulerTaskDto,omitempty"`
	Typegen249EmailCampaignSchedulerTaskRequest                *EmailCampaignSchedulerTaskRequest                 `json:"typegen_249_EmailCampaignSchedulerTaskRequest,omitempty"`
	Typegen250SmsCampaignSchedulerTaskRequest                  *SmsCampaignSchedulerTaskRequest                   `json:"typegen_250_SmsCampaignSchedulerTaskRequest,omitempty"`
	Typegen251PushCampaignSchedulerTaskRequest                 *PushCampaignSchedulerTaskRequest                  `json:"typegen_251_PushCampaignSchedulerTaskRequest,omitempty"`
	Typegen195MongoDbAggregateDto                              *MongoDbAggregateDto                               `json:"typegen_195_MongoDbAggregateDto,omitempty"`
	Typegen196MarketplaceIntegrationDto                        *MarketplaceIntegrationDto                         `json:"typegen_196_MarketplaceIntegrationDto,omitempty"`
	Typegen197MarketplaceFunctionDto                           *MarketplaceFunctionDto                            `json:"typegen_197_MarketplaceFunctionDto,omitempty"`
	Typegen198MarketplaceListingDto                            *MarketplaceListingDto                             `json:"typegen_198_MarketplaceListingDto,omitempty"`
	Typegen199MarketplaceFunctionDefinitionDto                 *MarketplaceFunctionDefinitionDto                  `json:"typegen_199_MarketplaceFunctionDefinitionDto,omitempty"`
	Typegen200MarketplaceFunctionParameterDto                  *MarketplaceFunctionParameterDto                   `json:"typegen_200_MarketplaceFunctionParameterDto,omitempty"`
	Typegen201EnableCode                                       *EnableCode                                        `json:"typegen_201_EnableCode,omitempty"`
	Typegen202DisableCode                                      *DisableCode                                       `json:"typegen_202_DisableCode,omitempty"`
	Typegen203GetCodeIntegrations                              *GetCodeIntegrations                               `json:"typegen_203_GetCodeIntegrations,omitempty"`
	Typegen204GetCodeIntegration                               *GetCodeIntegration                                `json:"typegen_204_GetCodeIntegration,omitempty"`
	Typegen205SaveCodeIntegration                              *SaveCodeIntegration                               `json:"typegen_205_SaveCodeIntegration,omitempty"`
	Typegen206TestCodeIntegration                              *TestCodeIntegration                               `json:"typegen_206_TestCodeIntegration,omitempty"`
	Typegen207ConfirmCodeIntegrationHumanDeliveryRequest       *ConfirmCodeIntegrationHumanDeliveryRequest        `json:"typegen_207_ConfirmCodeIntegrationHumanDeliveryRequest,omitempty"`
	Typegen209DeleteCodeIntegrationRequest                     *DeleteCodeIntegrationRequest                      `json:"typegen_209_DeleteCodeIntegrationRequest,omitempty"`
	Typegen210EnableCodeIntegrationRequest                     *EnableCodeIntegrationRequest                      `json:"typegen_210_EnableCodeIntegrationRequest,omitempty"`
	Typegen211DisableCodeIntegrationRequest                    *DisableCodeIntegrationRequest                     `json:"typegen_211_DisableCodeIntegrationRequest,omitempty"`
	Typegen212GetMarketplaceListings                           *GetMarketplaceListings                            `json:"typegen_212_GetMarketplaceListings,omitempty"`
	Typegen213GetMarketplaceListingFunctionTokens              *GetMarketplaceListingFunctionTokens               `json:"typegen_213_GetMarketplaceListingFunctionTokens,omitempty"`
	Typegen214GetMarketplaceIntegrations                       *GetMarketplaceIntegrations                        `json:"typegen_214_GetMarketplaceIntegrations,omitempty"`
	Typegen215GetMarketplaceIntegration                        *GetMarketplaceIntegration                         `json:"typegen_215_GetMarketplaceIntegration,omitempty"`
	Typegen216SaveMarketplaceIntegration                       *SaveMarketplaceIntegration                        `json:"typegen_216_SaveMarketplaceIntegration,omitempty"`
	Typegen217DeleteMarketplaceIntegration                     *DeleteMarketplaceIntegration                      `json:"typegen_217_DeleteMarketplaceIntegration,omitempty"`
	Typegen218EnableMarketplaceIntegration                     *EnableMarketplaceIntegration                      `json:"typegen_218_EnableMarketplaceIntegration,omitempty"`
	Typegen219DisableMarketplaceIntegration                    *DisableMarketplaceIntegration                     `json:"typegen_219_DisableMarketplaceIntegration,omitempty"`
	Typegen221GetMarketplaceFunctions                          *GetMarketplaceFunctions                           `json:"typegen_221_GetMarketplaceFunctions,omitempty"`
	Typegen222GetMarketplaceFunction                           *GetMarketplaceFunction                            `json:"typegen_222_GetMarketplaceFunction,omitempty"`
	Typegen223SaveMarketplaceFunction                          *SaveMarketplaceFunction                           `json:"typegen_223_SaveMarketplaceFunction,omitempty"`
	Typegen224DeleteMarketplaceFunction                        *DeleteMarketplaceFunction                         `json:"typegen_224_DeleteMarketplaceFunction,omitempty"`
	Typegen225EnableMarketplaceFunction                        *EnableMarketplaceFunction                         `json:"typegen_225_EnableMarketplaceFunction,omitempty"`
	Typegen226DisableMarketplaceFunction                       *DisableMarketplaceFunction                        `json:"typegen_226_DisableMarketplaceFunction,omitempty"`
	Typegen227GetMarketplaceFunctionTokens                     *GetMarketplaceFunctionTokens                      `json:"typegen_227_GetMarketplaceFunctionTokens,omitempty"`
	Typegen228InvokeMarketplaceFunction                        *InvokeMarketplaceFunction                         `json:"typegen_228_InvokeMarketplaceFunction,omitempty"`
	Typegen232GetMarketplaceListing                            *GetMarketplaceListing                             `json:"typegen_232_GetMarketplaceListing,omitempty"`
	Typegen233TestMarketplaceIntegration                       *TestMarketplaceIntegration                        `json:"typegen_233_TestMarketplaceIntegration,omitempty"`
	Typegen234TestMarketplaceIntegrationResponse               *TestMarketplaceIntegrationResponse                `json:"typegen_234_TestMarketplaceIntegrationResponse,omitempty"`
	Typegen235GetMarketplaceListingResponse                    *GetMarketplaceListingResponse                     `json:"typegen_235_GetMarketplaceListingResponse,omitempty"`
	Typegen230AdminPortalStructureDto                          *AdminPortalStructureDto                           `json:"typegen_230_AdminPortalStructureDto,omitempty"`
	Typegen231AdminPortalModuleDto                             *AdminPortalModuleDto                              `json:"typegen_231_AdminPortalModuleDto,omitempty"`
	Typegen236UserMessageEntryWireDto                          *UserMessageEntryWireDto                           `json:"typegen_236_UserMessageEntryWireDto,omitempty"`
	Typegen237AssistantTextEntryWireDto                        *AssistantTextEntryWireDto                         `json:"typegen_237_AssistantTextEntryWireDto,omitempty"`
	Typegen238AssistantQuestionEntryWireDto                    *AssistantQuestionEntryWireDto                     `json:"typegen_238_AssistantQuestionEntryWireDto,omitempty"`
	Typegen239UserAnswerEntryWireDto                           *UserAnswerEntryWireDto                            `json:"typegen_239_UserAnswerEntryWireDto,omitempty"`
	Typegen240PlanEntryWireDto                                 *PlanEntryWireDto                                  `json:"typegen_240_PlanEntryWireDto,omitempty"`
	Typegen241UserDecisionEntryWireDto                         *UserDecisionEntryWireDto                          `json:"typegen_241_UserDecisionEntryWireDto,omitempty"`
	Typegen242RunStepEntryWireDto                              *RunStepEntryWireDto                               `json:"typegen_242_RunStepEntryWireDto,omitempty"`
	Typegen243ActionPendingEntryWireDto                        *ActionPendingEntryWireDto                         `json:"typegen_243_ActionPendingEntryWireDto,omitempty"`
	Typegen244NoticeEntryWireDto                               *NoticeEntryWireDto                                `json:"typegen_244_NoticeEntryWireDto,omitempty"`
	Typegen245ConversationSnapshotEntryWireDto                 *ConversationSnapshotEntryWireDto                  `json:"typegen_245_ConversationSnapshotEntryWireDto,omitempty"`
	Typegen269FunctionRefDto                                   *FunctionRefDto                                    `json:"typegen_269_FunctionRefDto,omitempty"`
	Typegen270CodeFunctionEventDto                             *CodeFunctionEventDto                              `json:"typegen_270_CodeFunctionEventDto,omitempty"`
	Typegen271CodeFunctionContextDto                           *CodeFunctionContextDto                            `json:"typegen_271_CodeFunctionContextDto,omitempty"`
	Typegen272CodeFunctionCallerDto                            *CodeFunctionCallerDto                             `json:"typegen_272_CodeFunctionCallerDto,omitempty"`
	Typegen273CodeFunctionRunAsDto                             *CodeFunctionRunAsDto                              `json:"typegen_273_CodeFunctionRunAsDto,omitempty"`
	Typegen274CodeFunctionDataDto                              *CodeFunctionDataDto                               `json:"typegen_274_CodeFunctionDataDto,omitempty"`
	Typegen275DatabaseRecordChangeDto                          *DatabaseRecordChangeDto                           `json:"typegen_275_DatabaseRecordChangeDto,omitempty"`
	Typegen276UserChangeDto                                    *UserChangeDto                                     `json:"typegen_276_UserChangeDto,omitempty"`
	Typegen277FileChangeDto                                    *FileChangeDto                                     `json:"typegen_277_FileChangeDto,omitempty"`
	Typegen278PaymentFactDto                                   *PaymentFactDto                                    `json:"typegen_278_PaymentFactDto,omitempty"`
	Typegen279AiUsageEventDto                                  *AiUsageEventDto                                   `json:"typegen_279_AiUsageEventDto,omitempty"`
	Typegen280ScheduledTaskInfoDto                             *ScheduledTaskInfoDto                              `json:"typegen_280_ScheduledTaskInfoDto,omitempty"`
	Typegen281FakeCodeIntegrationDto                           *FakeCodeIntegrationDto                            `json:"typegen_281_FakeCodeIntegrationDto,omitempty"`
	Typegen282FakeCodeIntegrationRequest                       *FakeCodeIntegrationRequest                        `json:"typegen_282_FakeCodeIntegrationRequest,omitempty"`
	Typegen283CodeFunctionSchedulerTaskRequest                 *CodeFunctionSchedulerTaskRequest                  `json:"typegen_283_CodeFunctionSchedulerTaskRequest,omitempty"`
	Typegen284MarketplaceFunctionSchedulerTaskRequest          *MarketplaceFunctionSchedulerTaskRequest           `json:"typegen_284_MarketplaceFunctionSchedulerTaskRequest,omitempty"`
	Typegen309WorkflowSchedulerTaskRequest                     *WorkflowSchedulerTaskRequest                      `json:"typegen_309_WorkflowSchedulerTaskRequest,omitempty"`
	Typegen285AwsCloudWatchLoggingIntegrationRequest           *AwsCloudWatchLoggingIntegrationRequest            `json:"typegen_285_AwsCloudWatchLoggingIntegrationRequest,omitempty"`
	Typegen286AwsCloudWatchLoggingIntegrationDto               *AwsCloudWatchLoggingIntegrationDto                `json:"typegen_286_AwsCloudWatchLoggingIntegrationDto,omitempty"`
	Typegen324AzureMonitorLogsLoggingIntegrationRequest        *AzureMonitorLogsLoggingIntegrationRequest         `json:"typegen_324_AzureMonitorLogsLoggingIntegrationRequest,omitempty"`
	Typegen325AzureMonitorLogsLoggingIntegrationDto            *AzureMonitorLogsLoggingIntegrationDto             `json:"typegen_325_AzureMonitorLogsLoggingIntegrationDto,omitempty"`
	Typegen310GetQuickConnectProviders                         *GetQuickConnectProviders                          `json:"typegen_310_GetQuickConnectProviders,omitempty"`
	Typegen311StartPaymentsIntegrationConnect                  *StartPaymentsIntegrationConnect                   `json:"typegen_311_StartPaymentsIntegrationConnect,omitempty"`
	Typegen312GetIntegrationConnectTargets                     *GetIntegrationConnectTargets                      `json:"typegen_312_GetIntegrationConnectTargets,omitempty"`
	Typegen313CompletePaymentsIntegrationConnect               *CompletePaymentsIntegrationConnect                `json:"typegen_313_CompletePaymentsIntegrationConnect,omitempty"`
	Typegen314QuickConnectProviderDto                          *QuickConnectProviderDto                           `json:"typegen_314_QuickConnectProviderDto,omitempty"`
	Typegen315QuickConnectTargetDto                            *QuickConnectTargetDto                             `json:"typegen_315_QuickConnectTargetDto,omitempty"`
	Typegen316DisconnectPaymentsIntegrationConnect             *DisconnectPaymentsIntegrationConnect              `json:"typegen_316_DisconnectPaymentsIntegrationConnect,omitempty"`
	Typegen317PaymentsIntegrationConnectionDto                 *PaymentsIntegrationConnectionDto                  `json:"typegen_317_PaymentsIntegrationConnectionDto,omitempty"`
}

func (InternalsTypeGen) CreateResponseVoid() {}
func (InternalsTypeGen) HttpMethod() string  { return "GET" }

type SharedTypeGen struct {
	TypegenStringFieldDto              *StringFieldDto              `json:"typegen_StringFieldDto,omitempty"`
	TypegenDecimalFieldDto             *DecimalFieldDto             `json:"typegen_DecimalFieldDto,omitempty"`
	TypegenCurrencyFieldDto            *CurrencyFieldDto            `json:"typegen_CurrencyFieldDto,omitempty"`
	TypegenBooleanFieldDto             *BooleanFieldDto             `json:"typegen_BooleanFieldDto,omitempty"`
	TypegenDateFieldDto                *DateFieldDto                `json:"typegen_DateFieldDto,omitempty"`
	TypegenIntegerFieldDto             *IntegerFieldDto             `json:"typegen_IntegerFieldDto,omitempty"`
	TypegenGeolocationFieldDto         *GeolocationFieldDto         `json:"typegen_GeolocationFieldDto,omitempty"`
	TypegenTagsFieldDto                *TagsFieldDto                `json:"typegen_TagsFieldDto,omitempty"`
	TypegenFileFieldDto                *FileFieldDto                `json:"typegen_FileFieldDto,omitempty"`
	TypegenTaxonomySelectionFieldDto   *TaxonomySelectionFieldDto   `json:"typegen_TaxonomySelectionFieldDto,omitempty"`
	TypegenCollectionSelectionFieldDto *CollectionSelectionFieldDto `json:"typegen_CollectionSelectionFieldDto,omitempty"`
	TypegenUserSelectionFieldDto       *UserSelectionFieldDto       `json:"typegen_UserSelectionFieldDto,omitempty"`
	TypegenRoleSelectionFieldDto       *RoleSelectionFieldDto       `json:"typegen_RoleSelectionFieldDto,omitempty"`
	TypegenEnumSelectionFieldDto       *EnumSelectionFieldDto       `json:"typegen_EnumSelectionFieldDto,omitempty"`
	TypegenObjectFieldDto              *ObjectFieldDto              `json:"typegen_ObjectFieldDto,omitempty"`
	TypegenArrayFieldDto               *ArrayFieldDto               `json:"typegen_ArrayFieldDto,omitempty"`
	TypegenJsonFieldDto                *JsonFieldDto                `json:"typegen_JsonFieldDto,omitempty"`
}

func (SharedTypeGen) CreateResponseVoid() {}
func (SharedTypeGen) HttpMethod() string  { return "POST" }

// @Route("/{version}/echo", "GET")
type Echo struct {
	RequestBase
}

func (Echo) CreateResponse() (r EchoResponse) { return }
func (Echo) HttpMethod() string               { return "GET" }

// @Route("/{version}/public/projects/{ProjectId}/brand/{Kind}", "GET")
type GetPublicProjectBrandAsset struct {
	RequestBase
	ProjectId *string `json:"projectId,omitempty"`
	Kind      *string `json:"kind,omitempty"`
	V         *string `json:"v,omitempty"`
}

func (GetPublicProjectBrandAsset) CreateResponse() (r []byte) { return }
func (GetPublicProjectBrandAsset) HttpMethod() string         { return "GET" }

// @Route("/{version}/public/projects/{ProjectId}/config", "GET")
type GetPublicProjectConfig struct {
	RequestBase
	ProjectId *string `json:"projectId,omitempty"`
	Env       *string `json:"env,omitempty"`
}

func (GetPublicProjectConfig) CreateResponse() (r PublicProjectConfigDto) { return }
func (GetPublicProjectConfig) HttpMethod() string                         { return "GET" }

// @Route("/{version}/public/projects/{ProjectId}/legal/{Kind}", "GET")
type GetPublicProjectLegal struct {
	RequestBase
	ProjectId *string `json:"projectId,omitempty"`
	Kind      *string `json:"kind,omitempty"`
}

func (GetPublicProjectLegal) CreateResponse() (r PublicLegalDocumentDto) { return }
func (GetPublicProjectLegal) HttpMethod() string                         { return "GET" }

/** @description Check a trigger action's execution identity */
// @Route("/{version}/triggers/execution-identity/check", "POST")
// @Api(Description="Check a trigger action's execution identity")
// @DataContract
type CheckTriggerExecutionIdentityRequest struct {
	CodeMashRequestBase
	/** @description Which kind of trigger: Schema, Membership, Files, Payments or Ai. */
	// @DataMember
	// @ApiMember(Description="Which kind of trigger: Schema, Membership, Files, Payments or Ai.", IsRequired=true)
	TriggerType TriggerType `json:"triggerType"`
	/** @description The service user id (usr_…) to run as. Empty or 'default' = the env's default identity. */
	// @DataMember
	// @ApiMember(Description="The service user id (usr_…) to run as. Empty or 'default' = the env's default identity.")
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	/** @description The trigger action, as on the trigger save. */
	// @DataMember
	// @ApiMember(Description="The trigger action, as on the trigger save.", IsRequired=true)
	Action interface{} `json:"action"`
}

func (CheckTriggerExecutionIdentityRequest) CreateResponse() (r CheckTriggerExecutionIdentityResponse) {
	return
}
func (CheckTriggerExecutionIdentityRequest) HttpMethod() string { return "POST" }

/** @description Get one trigger in the shape its save takes (read → change → save) */
// @Route("/{version}/triggers/{id}/definition", "GET")
// @Api(Description="Get one trigger in the shape its save takes (read → change → save)")
// @DataContract
type GetTriggerDefinition struct {
	CodeMashRequestBase
	/** @description The trigger id (trg_…). */
	// @DataMember
	// @ApiMember(Description="The trigger id (trg_…).", IsRequired=true)
	Id string `json:"id"`
	/** @description Which module the trigger belongs to: Schema, Membership, Files, Payments or Ai. */
	// @DataMember
	// @ApiMember(Description="Which module the trigger belongs to: Schema, Membership, Files, Payments or Ai.", IsRequired=true)
	TriggerType TriggerType `json:"triggerType"`
	/** @description The collection (schema) id the trigger watches. Required for Schema triggers. */
	// @DataMember
	// @ApiMember(Description="The collection (schema) id the trigger watches. Required for Schema triggers.")
	SchemaId *string `json:"schemaId,omitempty"`
}

func (GetTriggerDefinition) CreateResponse() (r GetTriggerDefinitionResponse) { return }
func (GetTriggerDefinition) HttpMethod() string                               { return "GET" }

/** @description Get triggers that need attention */
// @Route("/{version}/triggers/attention", "GET")
// @Api(Description="Get triggers that need attention")
// @DataContract
type GetTriggersNeedingAttention struct {
	CodeMashRequestBase
	/** @description Which triggers: Membership, Schema, Files, Payments or Ai. */
	// @DataMember
	// @ApiMember(Description="Which triggers: Membership, Schema, Files, Payments or Ai.", IsRequired=true)
	TriggerType TriggerType `json:"triggerType"`
}

func (GetTriggersNeedingAttention) CreateResponse() (r GetTriggersNeedingAttentionResponse) { return }
func (GetTriggersNeedingAttention) HttpMethod() string                                      { return "GET" }

/** @description Lists one trigger's runs, newest first */
// @Route("/{version}/triggers/runs", "GET")
// @Api(Description="Lists one trigger's runs, newest first")
type GetTriggerRuns struct {
	CodeMashListPaginationRequestBase
	/** @description Which kind of trigger: Membership, Schema, Files, Payments or Ai. */
	// @ApiMember(Description="Which kind of trigger: Membership, Schema, Files, Payments or Ai.", IsRequired=true)
	TriggerType TriggerType `json:"triggerType"`
	/** @description The trigger (trg_…). */
	// @ApiMember(Description="The trigger (trg_…).", IsRequired=true)
	TriggerId string `json:"triggerId"`
	/** @description Only runs in this state: queued, running, succeeded, failed or skipped. */
	// @ApiMember(Description="Only runs in this state: queued, running, succeeded, failed or skipped.")
	Status *string `json:"status,omitempty"`
}

func (GetTriggerRuns) CreateResponse() (r GetTriggerRunsResponse) { return }
func (GetTriggerRuns) HttpMethod() string                         { return "GET" }

/** @description Reads one trigger run */
// @Route("/{version}/triggers/runs/{Id}", "GET")
// @Api(Description="Reads one trigger run")
type GetTriggerRun struct {
	CodeMashRequestBase
	/** @description The run id (trr_…). */
	// @ApiMember(Description="The run id (trr_…).", IsRequired=true)
	Id string `json:"id"`
	/** @description Which kind of trigger: Membership, Schema, Files, Payments or Ai. */
	// @ApiMember(Description="Which kind of trigger: Membership, Schema, Files, Payments or Ai.", IsRequired=true)
	TriggerType TriggerType `json:"triggerType"`
}

func (GetTriggerRun) CreateResponse() (r GetTriggerRunResponse) { return }
func (GetTriggerRun) HttpMethod() string                        { return "GET" }

/** @description Test a trigger's pre-action code against a sample record */
// @Route("/{version}/triggers/pre-execute-code/test", "POST")
// @Api(Description="Test a trigger's pre-action code against a sample record")
// @DataContract
type TestTriggerPreExecuteCode struct {
	CodeMashRequestBase
	/** @description The code to test, as saved in preExecuteCode: C# statements ending in 'return true;' or 'return false;', e.g. 'return New.status == "published";'. */
	// @DataMember
	// @ApiMember(Description="The code to test, as saved in preExecuteCode: C# statements ending in 'return true;' or 'return false;', e.g. 'return New.status == \"published\";'.", IsRequired=true)
	Code string `json:"code"`
	/** @description Which kind of trigger the code is for: Schema, Membership, Files, Payments or Ai. */
	// @DataMember
	// @ApiMember(Description="Which kind of trigger the code is for: Schema, Membership, Files, Payments or Ai.", IsRequired=true)
	TriggerType TriggerType `json:"triggerType"`
	/** @description The sample record AFTER the change (the code's New), as a JSON object. Omit = empty (a delete). */
	// @DataMember
	// @ApiMember(Description="The sample record AFTER the change (the code's New), as a JSON object. Omit = empty (a delete).")
	NewRecord *string `json:"newRecord,omitempty"`
	/** @description The sample record BEFORE the change (the code's Old), as a JSON object. Omit = empty (an insert). */
	// @DataMember
	// @ApiMember(Description="The sample record BEFORE the change (the code's Old), as a JSON object. Omit = empty (an insert).")
	OldRecord *string `json:"oldRecord,omitempty"`
	/** @description What the code sees as Event.Kind: Inserted, Updated, Deleted or Other. Omit = Updated when both records are given, Inserted when only newRecord, Deleted when only oldRecord. */
	// @DataMember
	// @ApiMember(Description="What the code sees as Event.Kind: Inserted, Updated, Deleted or Other. Omit = Updated when both records are given, Inserted when only newRecord, Deleted when only oldRecord.")
	EventKind *string `json:"eventKind,omitempty"`
	/** @description What the code sees as Event.Name, e.g. database.record.updated. Optional. */
	// @DataMember
	// @ApiMember(Description="What the code sees as Event.Name, e.g. database.record.updated. Optional.")
	EventName *string `json:"eventName,omitempty"`
}

func (TestTriggerPreExecuteCode) CreateResponse() (r TestTriggerPreExecuteCodeResponse) { return }
func (TestTriggerPreExecuteCode) HttpMethod() string                                    { return "POST" }

// @Route("/{version}/account/flex-clusters", "GET")
// @DataContract
type GetFlexClusters struct {
	RequestBase
}

func (GetFlexClusters) CreateResponse() (r GetFlexClustersResponse) { return }
func (GetFlexClusters) HttpMethod() string                          { return "GET" }

// @Route("/{version}/account/flex-clusters/{flexClusterId}/upgrade", "POST")
// @DataContract
type UpgradeFlexCluster struct {
	RequestBase
	// @DataMember
	FlexClusterId *string `json:"flexClusterId,omitempty"`
	// @DataMember
	TierCode *string `json:"tierCode,omitempty"`
}

func (UpgradeFlexCluster) CreateResponse() (r EmptyResponse) { return }
func (UpgradeFlexCluster) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/profile", "GET")
type GetAccountProfile struct {
	RequestBase
}

func (GetAccountProfile) CreateResponse() (r GetAccountProfileResponse) { return }
func (GetAccountProfile) HttpMethod() string                            { return "GET" }

// @Route("/{version}/account/profile", "PUT")
// @DataContract
type UpdateAccountProfile struct {
	RequestBase
	/** @description Account owner's display name. */
	// @DataMember
	// @ApiMember(Description="Account owner's display name.", IsRequired=true)
	DisplayName string `json:"displayName"`
	/** @description Email address used for billing communications. */
	// @DataMember
	// @ApiMember(Description="Email address used for billing communications.")
	BillingEmail *string `json:"billingEmail,omitempty"`
	/** @description Email address used for operations communications. */
	// @DataMember
	// @ApiMember(Description="Email address used for operations communications.")
	OperationsEmail *string `json:"operationsEmail,omitempty"`
	/** @description Email address used for security-related communications. */
	// @DataMember
	// @ApiMember(Description="Email address used for security-related communications.")
	SecurityEmail *string `json:"securityEmail,omitempty"`
}

func (UpdateAccountProfile) CreateResponse() (r EmptyResponse) { return }
func (UpdateAccountProfile) HttpMethod() string                { return "PUT" }

// @Route("/{version}/account/verify/resend", "POST")
type ResendAccountVerificationToken struct {
	RequestBase
}

func (ResendAccountVerificationToken) CreateResponse() (r EmptyResponse) { return }
func (ResendAccountVerificationToken) HttpMethod() string                { return "POST" }

/** @description Get Account Status. */
// @Route("/{version}/account/status", "GET")
// @Api(Description="Get Account Status.")
type GetAccountStatus struct {
	RequestBase
}

func (GetAccountStatus) CreateResponse() (r GetAccountStatusResponse) { return }
func (GetAccountStatus) HttpMethod() string                           { return "GET" }

// @Route("/{version}/account/stripe/discount/check", "POST")
// @DataContract
type CheckBundleDiscount struct {
	RequestBase
	// @DataMember
	Code *string `json:"code,omitempty"`
	// @DataMember
	Bundle *ManagedServiceBundle `json:"bundle,omitempty"`
	// @DataMember
	BillingPeriod *SubscriptionBillingPeriod `json:"billingPeriod,omitempty"`
}

func (CheckBundleDiscount) CreateResponse() (r CheckBundleDiscountResponse) { return }
func (CheckBundleDiscount) HttpMethod() string                              { return "POST" }

// @Route("/{version}/account/stripe/discount", "POST")
// @DataContract
type ApplyBundleDiscount struct {
	RequestBase
	// @DataMember
	Code *string `json:"code,omitempty"`
}

func (ApplyBundleDiscount) CreateResponse() (r EmptyResponse) { return }
func (ApplyBundleDiscount) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/stripe/change-bundle", "POST")
// @DataContract
type ChangeManagedServiceBundle struct {
	RequestBase
	// @DataMember
	Bundle *ManagedServiceBundle `json:"bundle,omitempty"`
	// @DataMember
	BillingPeriod *SubscriptionBillingPeriod `json:"billingPeriod,omitempty"`
}

func (ChangeManagedServiceBundle) CreateResponse() (r EmptyResponse) { return }
func (ChangeManagedServiceBundle) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/stripe/create-checkout-session", "POST")
// @DataContract
type CreateStripeCheckoutSession struct {
	RequestBase
	// @DataMember
	SubscriptionType SubscriptionType `json:"subscriptionType,omitempty"`
	// @DataMember
	Bundle *ManagedServiceBundle `json:"bundle,omitempty"`
	// @DataMember
	BillingPeriod *SubscriptionBillingPeriod `json:"billingPeriod,omitempty"`
	// @DataMember
	Domain *string `json:"domain,omitempty"`
	// @DataMember
	NewProjectSessionId *string `json:"newProjectSessionId,omitempty"`
	// @DataMember
	ReturnUrl *string `json:"returnUrl,omitempty"`
	// @DataMember
	DiscountCode *string `json:"discountCode,omitempty"`
	// @DataMember
	Region *string `json:"region,omitempty"`
	// @DataMember
	WithoutTrial *bool `json:"withoutTrial,omitempty"`
	// @DataMember
	TrialInvite *string `json:"trialInvite,omitempty"`
	// @DataMember
	Embedded *bool `json:"embedded,omitempty"`
}

func (CreateStripeCheckoutSession) CreateResponse() (r CreateStripeCheckoutSessionResponse) { return }
func (CreateStripeCheckoutSession) HttpMethod() string                                      { return "POST" }

// @Route("/{version}/account/stripe/get-portal-url", "POST")
// @DataContract
type GetStripeBillingPortalUrl struct {
	RequestBase
	/** @description Which subscription (e.g. main account plan) to open the billing portal for. */
	// @DataMember
	// @ApiMember(Description="Which subscription (e.g. main account plan) to open the billing portal for.")
	SubscriptionType SubscriptionType `json:"subscriptionType,omitempty"`
	/** @description URL to return to after the customer leaves the billing portal. */
	// @DataMember
	// @ApiMember(Description="URL to return to after the customer leaves the billing portal.")
	ReturnUrl *string `json:"returnUrl,omitempty"`
}

func (GetStripeBillingPortalUrl) CreateResponse() (r GetStripeBillingPortalUrlResponse) { return }
func (GetStripeBillingPortalUrl) HttpMethod() string                                    { return "POST" }

// @Route("/{version}/account/stripe/bundles", "GET")
// @DataContract
type GetManagedServiceBundles struct {
	RequestBase
}

func (GetManagedServiceBundles) CreateResponse() (r GetManagedServiceBundlesResponse) { return }
func (GetManagedServiceBundles) HttpMethod() string                                   { return "GET" }

// @Route("/{version}/account/stripe/extra-regions", "POST")
// @DataContract
type SetExtraRegions struct {
	RequestBase
	// @DataMember
	ExtraRegions *int `json:"extraRegions,omitempty"`
}

func (SetExtraRegions) CreateResponse() (r EmptyResponse) { return }
func (SetExtraRegions) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/team/member", "POST")
type CreateTeamMemberFromInvitation struct {
	RequestBase
	/** @description Display name of the account holder */
	// @ApiMember(DataType="string", Description="Display name of the account holder", IsRequired=true, Name="DisplayName", ParameterType="form")
	DisplayName string `json:"displayName"`
	/** @description Token from invitation email */
	// @ApiMember(DataType="string", Description="Token from invitation email", IsRequired=true, Name="Token", ParameterType="form")
	Token string `json:"token"`
	/** @description Set password for a new account */
	// @ApiMember(DataType="string", Description="Set password for a new account", Format="password", IsRequired=true, Name="Password", ParameterType="form")
	Password string `json:"password"`
}

func (CreateTeamMemberFromInvitation) CreateResponse() (r CreateTeamMemberFromInvitationResponse) {
	return
}
func (CreateTeamMemberFromInvitation) HttpMethod() string { return "POST" }

// @Route("/{version}/account/trial-waitlist", "POST")
// @DataContract
type JoinTrialWaitlistRequest struct {
	RequestBase
	// @DataMember
	Region *string `json:"region,omitempty"`
	// @DataMember
	Consent bool `json:"consent,omitempty"`
	// @DataMember
	ConsentVersion *string `json:"consentVersion,omitempty"`
}

func (JoinTrialWaitlistRequest) CreateResponse() (r TrialWaitlistResponse) { return }
func (JoinTrialWaitlistRequest) HttpMethod() string                        { return "POST" }

// @Route("/{version}/account/trial-waitlist/intake", "POST")
// @DataContract
type TrialWaitlistIntakeRequest struct {
	RequestBase
	// @DataMember
	Email *string `json:"email,omitempty"`
	// @DataMember
	Region *string `json:"region,omitempty"`
	// @DataMember
	Consent bool `json:"consent,omitempty"`
	// @DataMember
	ConsentVersion *string `json:"consentVersion,omitempty"`
}

func (TrialWaitlistIntakeRequest) CreateResponse() (r TrialWaitlistResponse) { return }
func (TrialWaitlistIntakeRequest) HttpMethod() string                        { return "POST" }

// @Route("/{version}/account/trial-availability", "GET")
// @DataContract
type GetTrialAvailabilityRequest struct {
	RequestBase
	// @DataMember
	Region *string `json:"region,omitempty"`
}

func (GetTrialAvailabilityRequest) CreateResponse() (r TrialAvailabilityResponse) { return }
func (GetTrialAvailabilityRequest) HttpMethod() string                            { return "GET" }

/** @description Get Account Usage Billing. */
// @Route("/{version}/account/usage-billing", "GET")
// @Api(Description="Get Account Usage Billing.")
type GetAccountUsageBilling struct {
	RequestBase
}

func (GetAccountUsageBilling) CreateResponse() (r GetAccountUsageBillingResponse) { return }
func (GetAccountUsageBilling) HttpMethod() string                                 { return "GET" }

/** @description Get the account's current month costs: plan, extra usage, database clusters with their databases, add-ons, other regions. */
// @Route("/{version}/account/costs/current-month", "GET")
// @Api(Description="Get the account's current month costs: plan, extra usage, database clusters with their databases, add-ons, other regions.")
type GetAccountCurrentMonthCosts struct {
	RequestBase
}

func (GetAccountCurrentMonthCosts) CreateResponse() (r GetAccountCurrentMonthCostsResponse) { return }
func (GetAccountCurrentMonthCosts) HttpMethod() string                                      { return "GET" }

// @Route("/{version}/account/verify", "POST")
type VerifyAccount struct {
	RequestBase
	Token     string `json:"token"`
	AccountId string `json:"accountId"`
}

func (VerifyAccount) CreateResponse() (r EmptyResponse) { return }
func (VerifyAccount) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/projects/{projectId}/notifications/settings/group", "DELETE")
type DeleteNotificationsGroup struct {
	CodeMashRequestBase
	/** @description Tag identifying the notification group to remove. */
	// @ApiMember(Description="Tag identifying the notification group to remove.", IsRequired=true)
	GroupTag string `json:"groupTag"`
}

func (DeleteNotificationsGroup) CreateResponse() (r EmptyResponse) { return }
func (DeleteNotificationsGroup) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/account/projects/{projectId}/notifications/settings/tag", "DELETE")
type DeleteNotificationsTag struct {
	CodeMashRequestBase
	/** @description Tag identifying the notification tag to delete. */
	// @ApiMember(Description="Tag identifying the notification tag to delete.", IsRequired=true)
	Tag string `json:"tag"`
}

func (DeleteNotificationsTag) CreateResponse() (r EmptyResponse) { return }
func (DeleteNotificationsTag) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/account/projects/{projectId}/notifications/settings/group/tag", "DELETE")
type RemoveTagFromNotificationsGroup struct {
	CodeMashRequestBase
	/** @description Tag identifying the notification group. */
	// @ApiMember(Description="Tag identifying the notification group.", IsRequired=true)
	GroupTag string `json:"groupTag"`
	/** @description Tag identifying the notification tag to remove from the group. */
	// @ApiMember(Description="Tag identifying the notification tag to remove from the group.", IsRequired=true)
	Tag string `json:"tag"`
}

func (RemoveTagFromNotificationsGroup) CreateResponse() (r EmptyResponse) { return }
func (RemoveTagFromNotificationsGroup) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/account/projects/{projectId}/notifications/settings/group", "POST")
type SaveNotificationsGroup struct {
	CodeMashRequestBase
	/** @description The group's tag and translations to save. The tag identifies the group; translations provide its display name per locale. */
	// @ApiMember(Description="The group's tag and translations to save. The tag identifies the group; translations provide its display name per locale.", IsRequired=true)
	GroupDefinition GroupDefinitionDto `json:"groupDefinition"`
	/** @description Communication channel (e.g. Email, Push) this group belongs to. */
	// @ApiMember(Description="Communication channel (e.g. Email, Push) this group belongs to.")
	Channel CommunicationChannel `json:"channel,omitempty"`
	/** @description If moving the group to a different channel, the channel it currently belongs to. */
	// @ApiMember(Description="If moving the group to a different channel, the channel it currently belongs to.")
	OriginChannel *CommunicationChannel `json:"originChannel,omitempty"`
}

func (SaveNotificationsGroup) CreateResponse() (r EmptyResponse) { return }
func (SaveNotificationsGroup) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/projects/{projectId}/notifications/settings/tag", "POST")
type SaveNotificationsTag struct {
	CodeMashRequestBase
	/** @description The tag's identifier, translations, and default per-delivery-channel enabled/disabled settings. */
	// @ApiMember(Description="The tag's identifier, translations, and default per-delivery-channel enabled/disabled settings.", IsRequired=true)
	TagDefinition TagDefinitionDto `json:"tagDefinition"`
	/** @description Communication channel (e.g. Email, Push) this tag belongs to. */
	// @ApiMember(Description="Communication channel (e.g. Email, Push) this tag belongs to.")
	Channel *CommunicationChannel `json:"channel,omitempty"`
	/** @description Tag of the group this notification tag should be placed under, if any. */
	// @ApiMember(Description="Tag of the group this notification tag should be placed under, if any.")
	GroupTag *string `json:"groupTag,omitempty"`
}

func (SaveNotificationsTag) CreateResponse() (r EmptyResponse) { return }
func (SaveNotificationsTag) HttpMethod() string                { return "POST" }

/** @description Create a new backend project. */
// @Route("/{version}/account/projects", "POST")
// @Api(Description="Create a new backend project.")
// @DataContract
type CreateProjectRequest struct {
	RequestBase
	// @DataMember
	Integration interface{} `json:"integration"`
	/** @description Project name, unique per account. */
	// @DataMember
	// @ApiMember(Description="Project name, unique per account.")
	ProjectName string `json:"projectName"`
	/** @description Region code for the primary region, e.g. 'nb-eu-germany'. Use a code from get_account_regions. */
	// @DataMember
	// @ApiMember(Description="Region code for the primary region, e.g. 'nb-eu-germany'. Use a code from get_account_regions.")
	PrimaryRegion *string `json:"primaryRegion,omitempty"`
	// @DataMember
	AdditionalRegions []string `json:"additionalRegions,omitempty"`
	// @DataMember
	Description *string `json:"description,omitempty"`
}

func (CreateProjectRequest) CreateResponse() (r IdResponse) { return }
func (CreateProjectRequest) HttpMethod() string             { return "POST" }

/** @description Deletes project */
// @Route("/{version}/account/projects/{projectId}", "DELETE")
// @Api(Description="Deletes project")
type DeleteProject struct {
	CodeMashRequestBase
}

func (DeleteProject) CreateResponse() (r EmptyResponse) { return }
func (DeleteProject) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/account/projects/environments", "POST")
// @DataContract
type CreateProjectEnvironmentRequest struct {
	CodeMashRequestBase
	/** @description Name for the new environment (e.g. 'TEST', 'STAGING'). A-Z/0-9/space, up to 15 chars, cannot be PROD. */
	// @DataMember
	// @ApiMember(Description="Name for the new environment (e.g. 'TEST', 'STAGING'). A-Z/0-9/space, up to 15 chars, cannot be PROD.", IsRequired=true)
	EnvironmentName string `json:"environmentName"`
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (CreateProjectEnvironmentRequest) CreateResponse() (r EmptyResponse) { return }
func (CreateProjectEnvironmentRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/projects/environments/{environmentName}", "DELETE")
// @DataContract
type DeleteProjectEnvironmentRequest struct {
	CodeMashRequestBase
	/** @description Name of the environment to delete (from get_project_environments), e.g. 'TEST'. PROD is rejected. */
	// @DataMember
	// @ApiMember(Description="Name of the environment to delete (from get_project_environments), e.g. 'TEST'. PROD is rejected.", IsRequired=true)
	EnvironmentName string `json:"environmentName"`
}

func (DeleteProjectEnvironmentRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteProjectEnvironmentRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/account/projects/environments/{environmentName}/rank", "PATCH")
// @DataContract
type SetEnvironmentRankRequest struct {
	CodeMashRequestBase
	/** @description Name of the environment to re-rank (from get_project_environments). */
	// @DataMember
	// @ApiMember(Description="Name of the environment to re-rank (from get_project_environments).", IsRequired=true)
	EnvironmentName string `json:"environmentName"`
	/** @description New promotion-ladder rank. Out-of-range values are clamped and ranks re-normalized. */
	// @DataMember
	// @ApiMember(Description="New promotion-ladder rank. Out-of-range values are clamped and ranks re-normalized.")
	Rank int `json:"rank,omitempty"`
}

func (SetEnvironmentRankRequest) CreateResponse() (r EmptyResponse) { return }
func (SetEnvironmentRankRequest) HttpMethod() string                { return "PATCH" }

// @Route("/{version}/account/projects/environments/promote", "POST")
// @DataContract
type PromoteEnvironmentRequest struct {
	CodeMashRequestBase
	/** @description Environment to promote FROM (source of truth for this promotion). */
	// @DataMember
	// @ApiMember(Description="Environment to promote FROM (source of truth for this promotion).", IsRequired=true)
	SourceEnv string `json:"sourceEnv"`
	/** @description Environment to promote INTO. Must be higher on the promotion ladder than SourceEnv. */
	// @DataMember
	// @ApiMember(Description="Environment to promote INTO. Must be higher on the promotion ladder than SourceEnv.", IsRequired=true)
	TargetEnv string `json:"targetEnv"`
	/** @description When true, only returns the promotion plan (including deletions) without applying it or copying secrets. Use this to preview before a real run. */
	// @DataMember
	// @ApiMember(Description="When true, only returns the promotion plan (including deletions) without applying it or copying secrets. Use this to preview before a real run.")
	DryRun bool `json:"dryRun,omitempty"`
	/** @description Must be true for a real run that deletes a collection holding records in the target (the preview lists each with recordCount). Without it the run refuses and changes nothing. */
	// @DataMember
	// @ApiMember(Description="Must be true for a real run that deletes a collection holding records in the target (the preview lists each with recordCount). Without it the run refuses and changes nothing.")
	ConfirmRecordLoss bool `json:"confirmRecordLoss,omitempty"`
	/** @description Per source integration id: action 'seed' (copy it with its secret into the target), 'skip' (leave it out) or 'map' (mapToId: a target integration of the same module the promoted content should use). Missing ids use the default: Fake providers 'seed' (unless the target already has its own Fake of that module), everything else 'skip'. */
	// @DataMember
	// @ApiMember(Description="Per source integration id: action 'seed' (copy it with its secret into the target), 'skip' (leave it out) or 'map' (mapToId: a target integration of the same module the promoted content should use). Missing ids use the default: Fake providers 'seed' (unless the target already has its own Fake of that module), everything else 'skip'.")
	IntegrationChoices []PromotionIntegrationChoiceDto `json:"integrationChoices,omitempty"`
}

func (PromoteEnvironmentRequest) CreateResponse() (r PromoteEnvironmentResponse) { return }
func (PromoteEnvironmentRequest) HttpMethod() string                             { return "POST" }

// @Route("/{version}/account/projects/environments/promote/rollback", "POST")
// @DataContract
type RollbackPromotionRequest struct {
	CodeMashRequestBase
	/** @description Environment whose content should be rolled back. */
	// @DataMember
	// @ApiMember(Description="Environment whose content should be rolled back.", IsRequired=true)
	TargetEnv string `json:"targetEnv"`
	/** @description The fromVersion anchor returned by the promote_environment call being rolled back. */
	// @DataMember
	// @ApiMember(Description="The fromVersion anchor returned by the promote_environment call being rolled back.", IsRequired=true)
	FromVersion int64 `json:"fromVersion"`
	/** @description When true, only returns the rollback plan without applying it. */
	// @DataMember
	// @ApiMember(Description="When true, only returns the rollback plan without applying it.")
	DryRun bool `json:"dryRun,omitempty"`
	/** @description Must be true when the rollback deletes a collection holding records in the target. */
	// @DataMember
	// @ApiMember(Description="Must be true when the rollback deletes a collection holding records in the target.")
	ConfirmRecordLoss bool `json:"confirmRecordLoss,omitempty"`
}

func (RollbackPromotionRequest) CreateResponse() (r PromoteEnvironmentResponse) { return }
func (RollbackPromotionRequest) HttpMethod() string                             { return "POST" }

// @Route("/{version}/account/projects/environments/built-ins/repair", "POST")
// @DataContract
type RepairEnvironmentBuiltInsRequest struct {
	CodeMashRequestBase
	/** @description The environment to repair. Empty = every environment except PROD. */
	// @DataMember
	// @ApiMember(Description="The environment to repair. Empty = every environment except PROD.")
	EnvironmentName *string `json:"environmentName,omitempty"`
	/** @description When true, only returns what would be done. */
	// @DataMember
	// @ApiMember(Description="When true, only returns what would be done.")
	DryRun bool `json:"dryRun,omitempty"`
}

func (RepairEnvironmentBuiltInsRequest) CreateResponse() (r RepairEnvironmentBuiltInsResponse) {
	return
}
func (RepairEnvironmentBuiltInsRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/projects/environments", "GET")
// @DataContract
type GetProjectEnvironments struct {
	CodeMashRequestBase
}

func (GetProjectEnvironments) CreateResponse() (r GetProjectEnvironmentsResponse) { return }
func (GetProjectEnvironments) HttpMethod() string                                 { return "GET" }

// @Route("/{version}/account/projects/environments/{environmentName}/admin-url", "PATCH")
// @DataContract
type UpdateEnvironmentAdminUrl struct {
	CodeMashRequestBase
	/** @description Name of the environment (from get_project_environments), e.g. 'TEST' or 'PROD'. */
	// @DataMember
	// @ApiMember(Description="Name of the environment (from get_project_environments), e.g. 'TEST' or 'PROD'.", IsRequired=true)
	EnvironmentName string `json:"environmentName"`
	/** @description The environment's admin portal address, e.g. https://test-admin.example.com. https, host and optional path, no query. Empty clears it (the project admin URL is used). */
	// @DataMember
	// @ApiMember(Description="The environment's admin portal address, e.g. https://test-admin.example.com. https, host and optional path, no query. Empty clears it (the project admin URL is used).")
	Url *string `json:"url,omitempty"`
}

func (UpdateEnvironmentAdminUrl) CreateResponse() (r EmptyResponse) { return }
func (UpdateEnvironmentAdminUrl) HttpMethod() string                { return "PATCH" }

// @Route("/{version}/account/projects/environments/{environmentName}/admin-url", "GET")
// @DataContract
type GetEnvironmentAdminUrl struct {
	CodeMashRequestBase
	/** @description Name of the environment (from get_project_environments), e.g. 'TEST'. */
	// @DataMember
	// @ApiMember(Description="Name of the environment (from get_project_environments), e.g. 'TEST'.", IsRequired=true)
	EnvironmentName string `json:"environmentName"`
}

func (GetEnvironmentAdminUrl) CreateResponse() (r GetEnvironmentAdminUrlResponse) { return }
func (GetEnvironmentAdminUrl) HttpMethod() string                                 { return "GET" }

/** @description Gets project info. */
// @Route("/{version}/account/projects/{projectId}", "GET")
// @Api(Description="Gets project info.")
type GetProject struct {
	CodeMashRequestBase
}

func (GetProject) CreateResponse() (r GetProjectResponse) { return }
func (GetProject) HttpMethod() string                     { return "GET" }

/** @description Retrieve projects list. */
// @Route("/{version}/account/projects", "GET")
// @Api(Description="Retrieve projects list.")
type GetProjects struct {
	RequestBase
}

func (GetProjects) CreateResponse() (r GetProjectsResponse) { return }
func (GetProjects) HttpMethod() string                      { return "GET" }

/** @description Get available project regions. */
// @Route("/{version}/account/regions", "GET")
// @Api(Description="Get available project regions.")
type GetAccountRegions struct {
	RequestBase
}

func (GetAccountRegions) CreateResponse() (r GetAccountRegionsResponse) { return }
func (GetAccountRegions) HttpMethod() string                            { return "GET" }

/** @description Gets the project health: problems with fix links, and home screen stats. */
// @Route("/{version}/account/projects/{projectId}/health", "GET")
// @Api(Description="Gets the project health: problems with fix links, and home screen stats.")
// @DataContract
type GetProjectHealth struct {
	CodeMashRequestBase
	/** @description Compute the health now instead of reading the last result (at most every 6 hours old). */
	// @DataMember
	// @ApiMember(Description="Compute the health now instead of reading the last result (at most every 6 hours old).")
	Refresh bool `json:"refresh,omitempty"`
	/** @description Days the user and e-mail numbers cover: 7, 30 (default) or 90. The problem list is the same for every period. */
	// @DataMember
	// @ApiMember(Description="Days the user and e-mail numbers cover: 7, 30 (default) or 90. The problem list is the same for every period.")
	PeriodDays *int `json:"periodDays,omitempty"`
	/** @description Only problems of this severity: Warning or Error. Empty = both. */
	// @DataMember
	// @ApiMember(Description="Only problems of this severity: Warning or Error. Empty = both.")
	Severity *ProjectHealthSeverity `json:"severity,omitempty"`
	/** @description Only problems of this module (Email, Files, Payments, …). Empty = every module. */
	// @DataMember
	// @ApiMember(Description="Only problems of this module (Email, Files, Payments, …). Empty = every module.")
	Module *ApplicationModule `json:"module,omitempty"`
	/** @description The page of problems to return, 0-based. Used with pageSize. */
	// @DataMember
	// @ApiMember(Description="The page of problems to return, 0-based. Used with pageSize.")
	PageNumber int `json:"pageNumber,omitempty"`
	/** @description Problems per page, 1 to 100. Empty = every matching problem. warningsTotal says how many match. */
	// @DataMember
	// @ApiMember(Description="Problems per page, 1 to 100. Empty = every matching problem. warningsTotal says how many match.")
	PageSize *int `json:"pageSize,omitempty"`
}

func (GetProjectHealth) CreateResponse() (r GetProjectHealthResponse) { return }
func (GetProjectHealth) HttpMethod() string                           { return "GET" }

/** @description Waits (bounded, server-side) for a project to finish provisioning and become active. */
// @Route("/{version}/account/projects/{projectId}/wait-active", "GET")
// @Api(Description="Waits (bounded, server-side) for a project to finish provisioning and become active.")
type WaitForProjectActiveRequest struct {
	CodeMashRequestBase
	/** @description Max seconds to wait before returning 'not active yet' (default 30, capped at 90). */
	// @ApiMember(Description="Max seconds to wait before returning 'not active yet' (default 30, capped at 90).")
	TimeoutSeconds *int `json:"timeoutSeconds,omitempty"`
}

func (WaitForProjectActiveRequest) CreateResponse() (r WaitForProjectActiveResponse) { return }
func (WaitForProjectActiveRequest) HttpMethod() string                               { return "GET" }

/** @description Gets project tokens. */
// @Route("/{version}/account/projects/{projectId}/tokens", "GET")
// @Api(Description="Gets project tokens.")
type GetProjectTokens struct {
	CodeMashRequestBase
	InitiatorId                *string `json:"initiatorId,omitempty"`
	RecipientId                *string `json:"recipientId,omitempty"`
	TargetUserId               *string `json:"targetUserId,omitempty"`
	MembershipTriggerOldUserId *string `json:"membershipTriggerOldUserId,omitempty"`
	MembershipTriggerNewUserId *string `json:"membershipTriggerNewUserId,omitempty"`
}

func (GetProjectTokens) CreateResponse() (r GetProjectTokensResponse) { return }
func (GetProjectTokens) HttpMethod() string                           { return "GET" }

/** @description Assigns the project's Admin Portal service user */
// @Route("/{version}/account/projects/{projectId}/settings/admin-portal/service-user", "PUT")
// @Api(Description="Assigns the project's Admin Portal service user")
type AssignAdminPortalServiceUserRequest struct {
	CodeMashRequestBase
	/** @description Id of the existing AuthType.Service user to assign as the project's Admin Portal service user. */
	// @ApiMember(Description="Id of the existing AuthType.Service user to assign as the project's Admin Portal service user.", IsRequired=true)
	ServiceUserId string `json:"serviceUserId"`
}

func (AssignAdminPortalServiceUserRequest) CreateResponse() (r EmptyResponse) { return }
func (AssignAdminPortalServiceUserRequest) HttpMethod() string                { return "PUT" }

/** @description Reads the Admin Portal layout/structure (service user only) */
// @Route("/{version}/account/projects/{projectId}/admin-portal/structure", "GET")
// @Api(Description="Reads the Admin Portal layout/structure (service user only)")
type GetAdminPortalStructure struct {
	CodeMashRequestBase
}

func (GetAdminPortalStructure) CreateResponse() (r AdminPortalStructureDto) { return }
func (GetAdminPortalStructure) HttpMethod() string                          { return "GET" }

/** @description Updates the project's admin-portal URL override */
// @Route("/{version}/account/projects/{projectId}/settings/admin-url", "PATCH")
// @Api(Description="Updates the project's admin-portal URL override")
type UpdateProjectAdminUrl struct {
	CodeMashRequestBase
	/** @description The address where you host the project's Admin Portal (for example https://admin.example.com). Its origin is added to the Allowed Origins. Null/empty: the project has no Admin Portal. */
	// @ApiMember(Description="The address where you host the project's Admin Portal (for example https://admin.example.com). Its origin is added to the Allowed Origins. Null/empty: the project has no Admin Portal.")
	Url *string `json:"url,omitempty"`
}

func (UpdateProjectAdminUrl) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectAdminUrl) HttpMethod() string                { return "PATCH" }

/** @description Creates a Stripe Checkout session for one AI credit pack of the project and returns its URL */
// @Route("/{version}/account/projects/{projectId}/ai/credits/checkout", "POST")
// @Api(Description="Creates a Stripe Checkout session for one AI credit pack of the project and returns its URL")
type CreateAiCreditPackCheckoutRequest struct {
	CodeMashRequestBase
	/** @description The pack to buy: pack-10 (€10 = 1 000 credits), pack-50 (€50 = 5 000), pack-200 (€200 = 20 000). Net prices; 1 credit = €0.01. */
	// @ApiMember(Description="The pack to buy: pack-10 (€10 = 1 000 credits), pack-50 (€50 = 5 000), pack-200 (€200 = 20 000). Net prices; 1 credit = €0.01.", IsRequired=true)
	Pack string `json:"pack"`
	/** @description Dashboard path the browser returns to after Stripe (aiCredits=paid or aiCredits=cancelled is added). Default: the dashboard root. */
	// @ApiMember(Description="Dashboard path the browser returns to after Stripe (aiCredits=paid or aiCredits=cancelled is added). Default: the dashboard root.")
	ReturnUrl *string `json:"returnUrl,omitempty"`
}

func (CreateAiCreditPackCheckoutRequest) CreateResponse() (r CreateAiCreditPackCheckoutResponse) {
	return
}
func (CreateAiCreditPackCheckoutRequest) HttpMethod() string { return "POST" }

/** @description Reads the project's end-user AI plans, the role → plan map and the default plan */
// @Route("/{version}/account/projects/{projectId}/ai/plans", "GET")
// @Api(Description="Reads the project's end-user AI plans, the role → plan map and the default plan")
type GetProjectAiPlans struct {
	CodeMashRequestBase
}

func (GetProjectAiPlans) CreateResponse() (r GetProjectAiPlansResponse) { return }
func (GetProjectAiPlans) HttpMethod() string                            { return "GET" }

/** @description Saves the project's end-user AI plans (the whole list) */
// @Route("/{version}/account/projects/{projectId}/ai/plans", "PUT")
// @Api(Description="Saves the project's end-user AI plans (the whole list)")
type UpdateProjectAiPlans struct {
	CodeMashRequestBase
	/** @description The complete list of plans (full replace). */
	// @ApiMember(Description="The complete list of plans (full replace).")
	Plans []AiPlanDto `json:"plans,omitempty"`
}

func (UpdateProjectAiPlans) CreateResponse() (r UpdateProjectAiPlansResponse) { return }
func (UpdateProjectAiPlans) HttpMethod() string                               { return "PUT" }

/** @description Saves which end-user AI plan each project role gets, and the default plan */
// @Route("/{version}/account/projects/{projectId}/ai/plans/assignments", "PUT")
// @Api(Description="Saves which end-user AI plan each project role gets, and the default plan")
type UpdateProjectAiPlanAssignments struct {
	CodeMashRequestBase
	/** @description Role → plan rows, in order; the first row whose role the user has wins. */
	// @ApiMember(Description="Role → plan rows, in order; the first row whose role the user has wins.")
	Roles []AiPlanRoleAssignmentDto `json:"roles,omitempty"`
	/** @description Plan id (aip_…) of users with no mapped role. Empty = no default. */
	// @ApiMember(Description="Plan id (aip_…) of users with no mapped role. Empty = no default.")
	DefaultPlanId *string `json:"defaultPlanId,omitempty"`
}

func (UpdateProjectAiPlanAssignments) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectAiPlanAssignments) HttpMethod() string                { return "PUT" }

/** @description Reads the project's AI chat settings for end users: on/off, default LLM and assistants */
// @Route("/{version}/account/projects/{projectId}/ai/settings", "GET")
// @Api(Description="Reads the project's AI chat settings for end users: on/off, default LLM and assistants")
type GetProjectAiSettings struct {
	CodeMashRequestBase
}

func (GetProjectAiSettings) CreateResponse() (r GetProjectAiSettingsResponse) { return }
func (GetProjectAiSettings) HttpMethod() string                               { return "GET" }

/** @description Saves the project's AI chat settings: on/off and the default LLM */
// @Route("/{version}/account/projects/{projectId}/ai/settings", "PUT")
// @Api(Description="Saves the project's AI chat settings: on/off and the default LLM")
type UpdateProjectAiSettings struct {
	CodeMashRequestBase
	/** @description True to show end-user AI chat in the Admin Portal, false to hide it. */
	// @ApiMember(Description="True to show end-user AI chat in the Admin Portal, false to hide it.")
	Enabled bool `json:"enabled,omitempty"`
	/** @description Default LLM integration id (int_…) for assistants without their own. Empty clears it. */
	// @ApiMember(Description="Default LLM integration id (int_…) for assistants without their own. Empty clears it.")
	DefaultLlmIntegrationId *string `json:"defaultLlmIntegrationId,omitempty"`
	/** @description Model of the default LLM. Empty = the integration's default model. */
	// @ApiMember(Description="Model of the default LLM. Empty = the integration's default model.")
	DefaultModel *string `json:"defaultModel,omitempty"`
}

func (UpdateProjectAiSettings) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectAiSettings) HttpMethod() string                { return "PUT" }

/** @description Saves the project's AI knowledge switches: embed uploaded files */
// @Route("/{version}/account/projects/{projectId}/ai/knowledge", "PUT")
// @Api(Description="Saves the project's AI knowledge switches: embed uploaded files")
type UpdateProjectAiKnowledge struct {
	CodeMashRequestBase
	/** @description True to put uploaded text files into the project's AI knowledge, false to stop. */
	// @ApiMember(Description="True to put uploaded text files into the project's AI knowledge, false to stop.")
	EmbedFiles bool `json:"embedFiles,omitempty"`
}

func (UpdateProjectAiKnowledge) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectAiKnowledge) HttpMethod() string                { return "PUT" }

/** @description Adds an end-user AI assistant to the project */
// @Route("/{version}/account/projects/{projectId}/ai/assistants", "POST")
// @Api(Description="Adds an end-user AI assistant to the project")
type CreateProjectAiAssistant struct {
	ProjectAiAssistantRequestBase
}

func (CreateProjectAiAssistant) CreateResponse() (r IdResponse) { return }
func (CreateProjectAiAssistant) HttpMethod() string             { return "POST" }

/** @description Updates an end-user AI assistant of the project (full replace) */
// @Route("/{version}/account/projects/{projectId}/ai/assistants/{assistantId}", "PUT")
// @Api(Description="Updates an end-user AI assistant of the project (full replace)")
type UpdateProjectAiAssistant struct {
	ProjectAiAssistantRequestBase
	/** @description Id of the assistant (ast_…). */
	// @ApiMember(Description="Id of the assistant (ast_…).", IsRequired=true)
	AssistantId string `json:"assistantId"`
}

func (UpdateProjectAiAssistant) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectAiAssistant) HttpMethod() string                { return "PUT" }

/** @description Removes an end-user AI assistant from the project */
// @Route("/{version}/account/projects/{projectId}/ai/assistants/{assistantId}", "DELETE")
// @Api(Description="Removes an end-user AI assistant from the project")
type DeleteProjectAiAssistant struct {
	CodeMashRequestBase
	/** @description Id of the assistant (ast_…). */
	// @ApiMember(Description="Id of the assistant (ast_…).", IsRequired=true)
	AssistantId string `json:"assistantId"`
}

func (DeleteProjectAiAssistant) CreateResponse() (r EmptyResponse) { return }
func (DeleteProjectAiAssistant) HttpMethod() string                { return "DELETE" }

/** @description Reads the project's AI usage this month: totals, per assistant, top users, per model, and the credit wallet */
// @Route("/{version}/account/projects/{projectId}/ai/usage", "GET")
// @Api(Description="Reads the project's AI usage this month: totals, per assistant, top users, per model, and the credit wallet")
type GetProjectAiUsage struct {
	CodeMashRequestBase
	/** @description How many users to list, biggest first. 1–100, default 10. */
	// @ApiMember(Description="How many users to list, biggest first. 1–100, default 10.")
	Top *int `json:"top,omitempty"`
}

func (GetProjectAiUsage) CreateResponse() (r GetProjectAiUsageResponse) { return }
func (GetProjectAiUsage) HttpMethod() string                            { return "GET" }

/** @description Updates project accent color */
// @Route("/{version}/account/projects/{projectId}/settings/accent-color", "PATCH")
// @Api(Description="Updates project accent color")
type UpdateProjectAccentColor struct {
	CodeMashRequestBase
	/** @description Hex color code, e.g. '#FF6D00'. */
	// @ApiMember(Description="Hex color code, e.g. '#FF6D00'.", IsRequired=true)
	Color string `json:"color"`
}

func (UpdateProjectAccentColor) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectAccentColor) HttpMethod() string                { return "PATCH" }

/** @description Updates project icon */
// @Route("/{version}/account/projects/{projectId}/settings/icon", "PATCH")
// @Api(Description="Updates project icon")
type UpdateProjectIcon struct {
	CodeMashRequestBase
	FileResource *FileResourceRefDto `json:"fileResource,omitempty"`
}

func (UpdateProjectIcon) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectIcon) HttpMethod() string                { return "PATCH" }

/** @description Updates project logo */
// @Route("/{version}/account/projects/{projectId}/settings/logo", "PATCH")
// @Api(Description="Updates project logo")
type UpdateProjectLogo struct {
	CodeMashRequestBase
	FileResource *FileResourceRefDto `json:"fileResource,omitempty"`
}

func (UpdateProjectLogo) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectLogo) HttpMethod() string                { return "PATCH" }

/** @description Updates project main color */
// @Route("/{version}/account/projects/{projectId}/settings/main-color", "PATCH")
// @Api(Description="Updates project main color")
type UpdateProjectMainColor struct {
	CodeMashRequestBase
	/** @description Hex color code, e.g. '#1A73E8'. */
	// @ApiMember(Description="Hex color code, e.g. '#1A73E8'.", IsRequired=true)
	Color string `json:"color"`
}

func (UpdateProjectMainColor) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectMainColor) HttpMethod() string                { return "PATCH" }

/** @description Updates project CORS settings */
// @Route("/{version}/account/projects/{projectId}/settings/origins", "PATCH")
// @Api(Description="Updates project CORS settings")
type UpdateProjectAllowedOrigins struct {
	CodeMashRequestBase
	/** @description The complete new list of allowed origin URLs, e.g. ["https://app.example.com", "https://example.com"]. An entry with no scheme (e.g. "example.com") defaults to https. Whatever is not in this list stops being allowed. */
	// @ApiMember(Description="The complete new list of allowed origin URLs, e.g. [\"https://app.example.com\", \"https://example.com\"]. An entry with no scheme (e.g. \"example.com\") defaults to https. Whatever is not in this list stops being allowed.")
	Origins []string `json:"origins,omitempty"`
	/** @description Optional. true removes the origin of the project's admin URL (where you host the Admin Portal) on purpose. Without it, a list that drops that origin is rejected with CM-ERRORS-PROJECTS-037, because your portal could no longer call the project's API. */
	// @ApiMember(Description="Optional. true removes the origin of the project's admin URL (where you host the Admin Portal) on purpose. Without it, a list that drops that origin is rejected with CM-ERRORS-PROJECTS-037, because your portal could no longer call the project's API.")
	RemoveAdminPortalOrigin *bool `json:"removeAdminPortalOrigin,omitempty"`
}

func (UpdateProjectAllowedOrigins) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectAllowedOrigins) HttpMethod() string                { return "PATCH" }

/** @description Update project default language */
// @Route("/{version}/account/projects/{projectId}/settings/default-language", "PATCH")
// @Api(Description="Update project default language")
type UpdateProjectDefaultLanguage struct {
	CodeMashRequestBase
	/** @description Language code, e.g. 'en' or 'de'. */
	// @ApiMember(Description="Language code, e.g. 'en' or 'de'.", IsRequired=true)
	DefaultLanguage string `json:"defaultLanguage"`
}

func (UpdateProjectDefaultLanguage) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectDefaultLanguage) HttpMethod() string                { return "PATCH" }

/** @description Updates project description */
// @Route("/{version}/account/projects/{projectId}/settings/description", "PATCH")
// @Api(Description="Updates project description")
type UpdateProjectDescription struct {
	CodeMashRequestBase
	/** @description The new description text. Omit (null) to clear the description. */
	// @ApiMember(Description="The new description text. Omit (null) to clear the description.")
	Description *string `json:"description,omitempty"`
}

func (UpdateProjectDescription) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectDescription) HttpMethod() string                { return "PATCH" }

/** @description Disables project */
// @Route("/{version}/account/projects/{projectId}/disable", "PATCH")
// @Api(Description="Disables project")
type DisableProject struct {
	CodeMashRequestBase
}

func (DisableProject) CreateResponse() (r EmptyResponse) { return }
func (DisableProject) HttpMethod() string                { return "PATCH" }

/** @description Enables project */
// @Route("/{version}/account/projects/{projectId}/enable", "PATCH")
// @Api(Description="Enables project")
type EnableProject struct {
	CodeMashRequestBase
}

func (EnableProject) CreateResponse() (r EmptyResponse) { return }
func (EnableProject) HttpMethod() string                { return "PATCH" }

/** @description Updates project languages */
// @Route("/{version}/account/projects/{projectId}/settings/languages", "PATCH")
// @Api(Description="Updates project languages")
type UpdateProjectLanguages struct {
	CodeMashRequestBase
	/** @description The complete new list of language codes, e.g. ["en", "de", "lt"]. */
	// @ApiMember(Description="The complete new list of language codes, e.g. [\"en\", \"de\", \"lt\"].", IsRequired=true)
	Languages []string `json:"languages"`
}

func (UpdateProjectLanguages) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectLanguages) HttpMethod() string                { return "PATCH" }

/** @description Checks which templates miss a (proposed) project language */
// @Route("/{version}/account/projects/{projectId}/settings/languages/check", "POST")
// @Api(Description="Checks which templates miss a (proposed) project language")
// @DataContract
type CheckProjectLanguages struct {
	CodeMashRequestBase
	/** @description Proposed default language code. Omit to use the current one. */
	// @DataMember
	// @ApiMember(Description="Proposed default language code. Omit to use the current one.")
	DefaultLanguage *string `json:"defaultLanguage,omitempty"`
	/** @description Proposed complete language list. Omit to use the current one. */
	// @DataMember
	// @ApiMember(Description="Proposed complete language list. Omit to use the current one.")
	Languages []string `json:"languages,omitempty"`
}

func (CheckProjectLanguages) CreateResponse() (r CheckProjectLanguagesResponse) { return }
func (CheckProjectLanguages) HttpMethod() string                                { return "POST" }

/** @description Updates the project's public legal documents (Terms & Conditions, Privacy Policy) */
// @Route("/{version}/account/projects/{projectId}/settings/legal", "PATCH")
// @Api(Description="Updates the project's public legal documents (Terms & Conditions, Privacy Policy)")
type UpdateProjectLegalDocuments struct {
	CodeMashRequestBase
	/** @description Terms & Conditions document, Markdown. Null/empty clears it. */
	// @ApiMember(Description="Terms & Conditions document, Markdown. Null/empty clears it.")
	TermsMarkdown *string `json:"termsMarkdown,omitempty"`
	/** @description Privacy Policy document, Markdown. Null/empty clears it. */
	// @ApiMember(Description="Privacy Policy document, Markdown. Null/empty clears it.")
	PrivacyMarkdown *string `json:"privacyMarkdown,omitempty"`
}

func (UpdateProjectLegalDocuments) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectLegalDocuments) HttpMethod() string                { return "PATCH" }

/** @description Updates project marketing url */
// @Route("/{version}/account/projects/{projectId}/settings/url", "PATCH")
// @Api(Description="Updates project marketing url")
type UpdateProjectUrl struct {
	CodeMashRequestBase
	/** @description The marketing site URL, e.g. 'https://example.com'. Omit (null) to clear. */
	// @ApiMember(Description="The marketing site URL, e.g. 'https://example.com'. Omit (null) to clear.")
	Url *string `json:"url,omitempty"`
}

func (UpdateProjectUrl) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectUrl) HttpMethod() string                { return "PATCH" }

/** @description Updates project name */
// @Route("/{version}/account/projects/{projectId}/settings/name", "PATCH")
// @Api(Description="Updates project name")
type UpdateProjectName struct {
	CodeMashRequestBase
	/** @description The new project name, unique per account. The short name (slug) in Cloud addresses is made from it; the project id does not change. */
	// @ApiMember(Description="The new project name, unique per account. The short name (slug) in Cloud addresses is made from it; the project id does not change.", IsRequired=true)
	Name string `json:"name"`
}

func (UpdateProjectName) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectName) HttpMethod() string                { return "PATCH" }

/** @description Updates project regions */
// @Route("/{version}/account/projects/{projectId}/settings/regions", "PATCH")
// @Api(Description="Updates project regions")
type UpdateProjectRegions struct {
	CodeMashRequestBase
	/** @description Primary region code, e.g. 'nb-eu-germany'. Immutable once set — omit to keep the current one; only set it on a project that has none. */
	// @ApiMember(Description="Primary region code, e.g. 'nb-eu-germany'. Immutable once set — omit to keep the current one; only set it on a project that has none.")
	PrimaryRegion *string `json:"primaryRegion,omitempty"`
	/** @description The complete new list of additional region codes (full replacement). A region that still hosts a provisioned database cluster cannot be removed. */
	// @ApiMember(Description="The complete new list of additional region codes (full replacement). A region that still hosts a provisioned database cluster cannot be removed.")
	AdditionalRegions []string `json:"additionalRegions,omitempty"`
}

func (UpdateProjectRegions) CreateResponse() (r EmptyResponse) { return }
func (UpdateProjectRegions) HttpMethod() string                { return "PATCH" }

/** @description This API endpoint allows users to create a new CodeMash account. */
// @Route("/{version}/account", "POST")
// @Api(Description="This API endpoint allows users to create a new CodeMash account.")
type CreateAccount struct {
	RequestBase
	/** @description Display name of the account holder */
	// @ApiMember(DataType="string", Description="Display name of the account holder", IsRequired=true, Name="DisplayName", ParameterType="form")
	DisplayName string `json:"displayName"`
	/** @description Real email of account holder */
	// @ApiMember(DataType="string", Description="Real email of account holder", IsRequired=true, Name="Email", ParameterType="form")
	Email string `json:"email"`
	/** @description Set password for a new account */
	// @ApiMember(DataType="string", Description="Set password for a new account", Format="password", IsRequired=true, Name="Password", ParameterType="form")
	Password string `json:"password"`
}

func (CreateAccount) CreateResponse() (r CreateAccountResponse) { return }
func (CreateAccount) HttpMethod() string                        { return "POST" }

// @Route("/{version}/account/2fa/devices", "GET")
type GetAccountTrustedDevicesRequest struct {
	RequestBase
}

func (GetAccountTrustedDevicesRequest) CreateResponse() (r AccountTrustedDevicesResponse) { return }
func (GetAccountTrustedDevicesRequest) HttpMethod() string                                { return "GET" }

// @Route("/{version}/account/2fa/devices/remove", "POST")
type RemoveAccountTrustedDevicesRequest struct {
	RequestBase
	Id  *string `json:"id,omitempty"`
	All bool    `json:"all,omitempty"`
}

func (RemoveAccountTrustedDevicesRequest) CreateResponse() (r AccountTrustedDevicesResponse) { return }
func (RemoveAccountTrustedDevicesRequest) HttpMethod() string                                { return "POST" }

// @Route("/{version}/account/2fa", "GET")
type GetAccountTwoFactorRequest struct {
	RequestBase
}

func (GetAccountTwoFactorRequest) CreateResponse() (r AccountTwoFactorResponse) { return }
func (GetAccountTwoFactorRequest) HttpMethod() string                           { return "GET" }

// @Route("/{version}/account/2fa/authenticator/start", "POST")
type StartAccountAuthenticatorRequest struct {
	RequestBase
	CurrentPassword string `json:"currentPassword"`
}

func (StartAccountAuthenticatorRequest) CreateResponse() (r AccountAuthenticatorSetupResponse) {
	return
}
func (StartAccountAuthenticatorRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/2fa/authenticator/confirm", "POST")
type ConfirmAccountAuthenticatorRequest struct {
	RequestBase
	Code string `json:"code"`
}

func (ConfirmAccountAuthenticatorRequest) CreateResponse() (r AccountTwoFactorResponse) { return }
func (ConfirmAccountAuthenticatorRequest) HttpMethod() string                           { return "POST" }

// @Route("/{version}/account/2fa/authenticator/remove", "POST")
type RemoveAccountAuthenticatorRequest struct {
	RequestBase
	CurrentPassword string `json:"currentPassword"`
}

func (RemoveAccountAuthenticatorRequest) CreateResponse() (r AccountTwoFactorResponse) { return }
func (RemoveAccountAuthenticatorRequest) HttpMethod() string                           { return "POST" }

// @Route("/{version}/account/2fa/team", "GET")
type GetAccountTeamTwoFactorRequest struct {
	RequestBase
}

func (GetAccountTeamTwoFactorRequest) CreateResponse() (r AccountTeamTwoFactorResponse) { return }
func (GetAccountTeamTwoFactorRequest) HttpMethod() string                               { return "GET" }

// @Route("/{version}/account/2fa/team/policy", "PUT")
type SetAccountTwoFactorPolicyRequest struct {
	RequestBase
	RequireAuthenticatorApp bool   `json:"requireAuthenticatorApp,omitempty"`
	CurrentPassword         string `json:"currentPassword"`
}

func (SetAccountTwoFactorPolicyRequest) CreateResponse() (r AccountTeamTwoFactorResponse) { return }
func (SetAccountTwoFactorPolicyRequest) HttpMethod() string                               { return "PUT" }

// @Route("/{version}/account/2fa/team/reset", "POST")
type ResetTeamMemberAuthenticatorRequest struct {
	RequestBase
	MemberId        string `json:"memberId"`
	CurrentPassword string `json:"currentPassword"`
}

func (ResetTeamMemberAuthenticatorRequest) CreateResponse() (r AccountTeamTwoFactorResponse) { return }
func (ResetTeamMemberAuthenticatorRequest) HttpMethod() string                               { return "POST" }

// @Route("/{version}/account/team/member/password", "POST")
type ChangeTeamMemberPassword struct {
	RequestBase
	Email           string `json:"email"`
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (ChangeTeamMemberPassword) CreateResponse() (r IdResponse) { return }
func (ChangeTeamMemberPassword) HttpMethod() string             { return "POST" }

// @Route("/{version}/account/team/member/create", "POST")
type CreateTeamMember struct {
	RequestBase
	Email          string              `json:"email"`
	DisplayName    *string             `json:"displayName,omitempty"`
	Password       *string             `json:"password,omitempty"`
	Roles          []string            `json:"roles,omitempty"`
	RoleProjects   map[string][]string `json:"roleProjects,omitempty"`
	SendInvitation bool                `json:"sendInvitation,omitempty"`
}

func (CreateTeamMember) CreateResponse() (r IdResponse) { return }
func (CreateTeamMember) HttpMethod() string             { return "POST" }

// @Route("/{version}/account/team/policies", "POST")
type CreateAccountPolicy struct {
	RequestBase
	/** @description Name for the new custom account policy. */
	// @ApiMember(Description="Name for the new custom account policy.", IsRequired=true)
	PolicyName string `json:"policyName"`
	/** @description Optional human-readable description of the policy's purpose. */
	// @ApiMember(Description="Optional human-readable description of the policy's purpose.")
	Description *string `json:"description,omitempty"`
	/** @description Raw JSON policy document, AWS-IAM style (Statement array of Effect/Action/Resource entries), matching PolicyDocument.schema.json. This defines which permissions the policy grants. */
	// @ApiMember(Description="Raw JSON policy document, AWS-IAM style (Statement array of Effect/Action/Resource entries), matching PolicyDocument.schema.json. This defines which permissions the policy grants.")
	PolicyDocumentJson *string `json:"policyDocumentJson,omitempty"`
}

func (CreateAccountPolicy) CreateResponse() (r IdResponse) { return }
func (CreateAccountPolicy) HttpMethod() string             { return "POST" }

// @Route("/{version}/account/team/roles", "POST")
type CreateAccountRole struct {
	RequestBase
	/** @description Name for the new custom account team role. */
	// @ApiMember(Description="Name for the new custom account team role.", IsRequired=true)
	RoleName string `json:"roleName"`
	/** @description Optional human-readable description of the role's purpose. */
	// @ApiMember(Description="Optional human-readable description of the role's purpose.")
	Description *string `json:"description,omitempty"`
	/** @description Public policy ids (from get_account_team_policies) to attach to this role. */
	// @ApiMember(Description="Public policy ids (from get_account_team_policies) to attach to this role.")
	Policies []string `json:"policies,omitempty"`
}

func (CreateAccountRole) CreateResponse() (r IdResponse) { return }
func (CreateAccountRole) HttpMethod() string             { return "POST" }

// @Route("/{version}/account/team/policies/{Id}", "DELETE")
type DeleteAccountPolicy struct {
	RequestBase
	/** @description Public policy id (from get_account_team_policies) to delete. */
	// @ApiMember(Description="Public policy id (from get_account_team_policies) to delete.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteAccountPolicy) CreateResponse() (r IdResponse) { return }
func (DeleteAccountPolicy) HttpMethod() string             { return "DELETE" }

// @Route("/{version}/account/team/roles/{Id}", "DELETE")
type DeleteAccountRole struct {
	RequestBase
	/** @description Role template id (from get_account_team_roles) to delete. */
	// @ApiMember(Description="Role template id (from get_account_team_roles) to delete.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteAccountRole) CreateResponse() (r IdResponse) { return }
func (DeleteAccountRole) HttpMethod() string             { return "DELETE" }

/** @description Gets account team members (collaborators) */
// @Route("/{version}/account/collaborators", "GET")
// @Api(Description="Gets account team members (collaborators)")
type GetAccountCollaborators struct {
	RequestBase
	/** @description Set true to also include the account owner in the list. */
	// @ApiMember(Description="Set true to also include the account owner in the list.")
	IncludeAccountOwner bool `json:"includeAccountOwner,omitempty"`
	/** @description Set true to only return members that have a registered push device. */
	// @ApiMember(Description="Set true to only return members that have a registered push device.")
	UserShouldHavePushDevice bool `json:"userShouldHavePushDevice,omitempty"`
	/** @description Optional project id — only members with access to that project. */
	// @ApiMember(Description="Optional project id — only members with access to that project.")
	ProjectId *string `json:"projectId,omitempty"`
	/** @description Optional filter: only these user ids. */
	// @ApiMember(Description="Optional filter: only these user ids.")
	UserIds []string `json:"userIds,omitempty"`
	/** @description Optional filter: only members having one of these role names. */
	// @ApiMember(Description="Optional filter: only members having one of these role names.")
	RoleNames []string `json:"roleNames,omitempty"`
	/** @description Cursor token — fetch the page AFTER this member (the list's startingAfter). */
	// @ApiMember(DataType="string", Description="Cursor token — fetch the page AFTER this member (the list's startingAfter).", Name="startingAfter", ParameterType="query")
	StartingAfter *string `json:"startingAfter,omitempty"`
	/** @description Cursor token — fetch the page BEFORE this member. */
	// @ApiMember(DataType="string", Description="Cursor token — fetch the page BEFORE this member.", Name="endingBefore", ParameterType="query")
	EndingBefore *string `json:"endingBefore,omitempty"`
	/** @description Members per page (default 20). */
	// @ApiMember(DataType="integer", Description="Members per page (default 20).", Format="int32", Name="pageSize", ParameterType="query")
	PageSize *int `json:"pageSize,omitempty"`
}

func (GetAccountCollaborators) CreateResponse() (r GetAccountCollaboratorsResponse) { return }
func (GetAccountCollaborators) HttpMethod() string                                  { return "GET" }

/** @description Gets one team member: names, e-mail, phone, account roles and push devices */
// @Route("/{version}/account/team/member/{MemberId}", "GET")
// @Api(Description="Gets one team member: names, e-mail, phone, account roles and push devices")
type GetTeamMember struct {
	RequestBase
	/** @description The team member's id (usr_…). */
	// @ApiMember(Description="The team member's id (usr_…).", IsRequired=true, ParameterType="path")
	MemberId string `json:"memberId"`
}

func (GetTeamMember) CreateResponse() (r GetTeamMemberResponse) { return }
func (GetTeamMember) HttpMethod() string                        { return "GET" }

// @Route("/{version}/account/team/password-policy", "GET")
type GetAccountPasswordPolicy struct {
	RequestBase
}

func (GetAccountPasswordPolicy) CreateResponse() (r GetAccountPasswordPolicyResponse) { return }
func (GetAccountPasswordPolicy) HttpMethod() string                                   { return "GET" }

// @Route("/{version}/account/team/policies", "GET")
type GetAccountTeamPolicies struct {
	RequestBase
}

func (GetAccountTeamPolicies) CreateResponse() (r GetAccountTeamPoliciesResponse) { return }
func (GetAccountTeamPolicies) HttpMethod() string                                 { return "GET" }

/** @description Removes a team member from the account */
// @Route("/{version}/account/team/member/{MemberId}", "DELETE")
// @Api(Description="Removes a team member from the account")
type RemoveTeamMember struct {
	RequestBase
	/** @description The team member's id (usr_…), as get_account_collaborators lists it. */
	// @ApiMember(Description="The team member's id (usr_…), as get_account_collaborators lists it.", IsRequired=true, ParameterType="path")
	MemberId string `json:"memberId"`
}

func (RemoveTeamMember) CreateResponse() (r IdResponse) { return }
func (RemoveTeamMember) HttpMethod() string             { return "DELETE" }

// @Route("/{version}/account/team/member/role-environments", "PUT")
type SetTeamMemberRoleEnvironmentsRequest struct {
	RequestBase
	/** @description The team member's id (usr_…), as GET /account/collaborators lists it. */
	// @ApiMember(Description="The team member's id (usr_…), as GET /account/collaborators lists it.", IsRequired=true)
	MemberId string `json:"memberId"`
	/** @description The account role the member holds: its id (acc_…_nr_…) or its template id (GUID, as GetAccountTeamRoles lists it). */
	// @ApiMember(Description="The account role the member holds: its id (acc_…_nr_…) or its template id (GUID, as GetAccountTeamRoles lists it).", IsRequired=true)
	RoleId string `json:"roleId"`
	/** @description Environment names, e.g. ["TEST"]. Empty = every environment. */
	// @ApiMember(Description="Environment names, e.g. [\"TEST\"]. Empty = every environment.")
	Environments []string `json:"environments,omitempty"`
}

func (SetTeamMemberRoleEnvironmentsRequest) CreateResponse() (r IdResponse) { return }
func (SetTeamMemberRoleEnvironmentsRequest) HttpMethod() string             { return "PUT" }

// @Route("/{version}/account/team/member/role-projects", "PUT")
type SetTeamMemberRoleProjectsRequest struct {
	RequestBase
	/** @description The team member's id (usr_…), as GET /account/collaborators lists it. */
	// @ApiMember(Description="The team member's id (usr_…), as GET /account/collaborators lists it.", IsRequired=true)
	MemberId string `json:"memberId"`
	/** @description The account role the member holds: its id (acc_…_nr_…) or its template id (GUID, as GetAccountTeamRoles lists it). */
	// @ApiMember(Description="The account role the member holds: its id (acc_…_nr_…) or its template id (GUID, as GetAccountTeamRoles lists it).", IsRequired=true)
	RoleId string `json:"roleId"`
	/** @description Project ids (pr_…) of this account. Empty = every project. */
	// @ApiMember(Description="Project ids (pr_…) of this account. Empty = every project.")
	Projects []string `json:"projects,omitempty"`
}

func (SetTeamMemberRoleProjectsRequest) CreateResponse() (r IdResponse) { return }
func (SetTeamMemberRoleProjectsRequest) HttpMethod() string             { return "PUT" }

// @Route("/{version}/account/team/roles", "GET")
type GetAccountTeamRoles struct {
	RequestBase
}

func (GetAccountTeamRoles) CreateResponse() (r GetAccountTeamRolesResponse) { return }
func (GetAccountTeamRoles) HttpMethod() string                              { return "GET" }

/** @description Send invite to team member */
// @Route("/{version}/account/team/member/invite", "POST")
// @Api(Description="Send invite to team member")
type SendInviteToTeamMember struct {
	RequestBase
	/** @description Email address the invitation is sent to. */
	// @ApiMember(Description="Email address the invitation is sent to.", IsRequired=true)
	Email string `json:"email"`
	/** @description Account role ids (GUIDs from get_account_team_roles) the member gets on accepting. Omit for the default member role. */
	// @ApiMember(Description="Account role ids (GUIDs from get_account_team_roles) the member gets on accepting. Omit for the default member role.")
	Roles []string `json:"roles,omitempty"`
	/** @description Optional, per role: the projects (pr_… ids) the role applies to, keyed by the role id (GUID from get_account_team_roles, or acc_…_nr_…). Each key must also be in `roles`. A role with no entry (or an empty list) applies to every project. The Account Administrator role can not be limited. */
	// @ApiMember(Description="Optional, per role: the projects (pr_… ids) the role applies to, keyed by the role id (GUID from get_account_team_roles, or acc_…_nr_…). Each key must also be in `roles`. A role with no entry (or an empty list) applies to every project. The Account Administrator role can not be limited.")
	RoleProjects map[string][]string `json:"roleProjects,omitempty"`
}

func (SendInviteToTeamMember) CreateResponse() (r EmptyResponse) { return }
func (SendInviteToTeamMember) HttpMethod() string                { return "POST" }

/** @description Lists the account's pending team invitations */
// @Route("/{version}/account/team/invitations", "GET")
// @Api(Description="Lists the account's pending team invitations")
type GetAccountTeamInvitations struct {
	RequestBase
}

func (GetAccountTeamInvitations) CreateResponse() (r GetAccountTeamInvitationsResponse) { return }
func (GetAccountTeamInvitations) HttpMethod() string                                    { return "GET" }

/** @description Cancels a pending team invitation */
// @Route("/{version}/account/team/invitations/{InvitationId}", "DELETE")
// @Api(Description="Cancels a pending team invitation")
type CancelTeamInvitation struct {
	RequestBase
	/** @description The invitation id, as get_account_team_invitations lists it. */
	// @ApiMember(Description="The invitation id, as get_account_team_invitations lists it.", IsRequired=true, ParameterType="path")
	InvitationId string `json:"invitationId"`
}

func (CancelTeamInvitation) CreateResponse() (r IdResponse) { return }
func (CancelTeamInvitation) HttpMethod() string             { return "DELETE" }

/** @description Updates a team member's display name, phone and/or account roles */
// @Route("/{version}/account/team/member", "PUT")
// @Api(Description="Updates a team member's display name, phone and/or account roles")
type UpdateTeamMember struct {
	RequestBase
	/** @description The team member's id (usr_…), as get_account_collaborators lists it. */
	// @ApiMember(Description="The team member's id (usr_…), as get_account_collaborators lists it.", IsRequired=true)
	MemberId string `json:"memberId"`
	/** @description New display name. Omit to keep the current one. */
	// @ApiMember(Description="New display name. Omit to keep the current one.")
	DisplayName *string `json:"displayName,omitempty"`
	/** @description The member's account roles after the change — REPLACES the current ones. Omit to keep the roles; an empty list removes every account role (the member stays on the team). */
	// @ApiMember(Description="The member's account roles after the change — REPLACES the current ones. Omit to keep the roles; an empty list removes every account role (the member stays on the team).")
	Roles []TeamMemberRoleInput `json:"roles,omitempty"`
	/** @description The member's phone in E.164 format (+ and the country code, then digits, e.g. +37060000000). Omit to keep it; an empty string removes it. */
	// @ApiMember(Description="The member's phone in E.164 format (+ and the country code, then digits, e.g. +37060000000). Omit to keep it; an empty string removes it.")
	Phone *string `json:"phone,omitempty"`
}

func (UpdateTeamMember) CreateResponse() (r IdResponse) { return }
func (UpdateTeamMember) HttpMethod() string             { return "PUT" }

// @Route("/{version}/account/team/policies", "PUT")
type UpdateAccountPolicy struct {
	RequestBase
	/** @description Public policy id (from get_account_team_policies) to update. */
	// @ApiMember(Description="Public policy id (from get_account_team_policies) to update.", IsRequired=true)
	Id string `json:"id"`
	/** @description New name for the policy. */
	// @ApiMember(Description="New name for the policy.", IsRequired=true)
	PolicyName string `json:"policyName"`
	/** @description Optional human-readable description of the policy's purpose. */
	// @ApiMember(Description="Optional human-readable description of the policy's purpose.")
	Description *string `json:"description,omitempty"`
	/** @description Raw JSON policy document, AWS-IAM style (Statement array of Effect/Action/Resource entries) — replaces the policy's current statement set. */
	// @ApiMember(Description="Raw JSON policy document, AWS-IAM style (Statement array of Effect/Action/Resource entries) — replaces the policy's current statement set.")
	PolicyDocumentJson *string `json:"policyDocumentJson,omitempty"`
}

func (UpdateAccountPolicy) CreateResponse() (r IdResponse) { return }
func (UpdateAccountPolicy) HttpMethod() string             { return "PUT" }

// @Route("/{version}/account/team/roles", "PUT")
type UpdateAccountRole struct {
	RequestBase
	/** @description Role template id (from get_account_team_roles) to update. */
	// @ApiMember(Description="Role template id (from get_account_team_roles) to update.", IsRequired=true)
	Id string `json:"id"`
	/** @description New name for the role. */
	// @ApiMember(Description="New name for the role.", IsRequired=true)
	RoleName string `json:"roleName"`
	/** @description Optional human-readable description of the role's purpose. */
	// @ApiMember(Description="Optional human-readable description of the role's purpose.")
	Description *string `json:"description,omitempty"`
	/** @description Public policy ids (from get_account_team_policies) to attach — replaces the current set. */
	// @ApiMember(Description="Public policy ids (from get_account_team_policies) to attach — replaces the current set.")
	Policies []string `json:"policies,omitempty"`
}

func (UpdateAccountRole) CreateResponse() (r IdResponse) { return }
func (UpdateAccountRole) HttpMethod() string             { return "PUT" }

// @Route("/{version}/account/session/api-token", "POST")
type CreateDashboardApiToken struct {
	RequestBase
}

func (CreateDashboardApiToken) CreateResponse() (r CreateDashboardApiTokenResponse) { return }
func (CreateDashboardApiToken) HttpMethod() string                                  { return "POST" }

// @Route("/{version}/account/password/reset/request", "POST")
type RequestAccountPasswordResetRequest struct {
	RequestBase
	Email string `json:"email"`
}

func (RequestAccountPasswordResetRequest) CreateResponse() (r EmptyResponse) { return }
func (RequestAccountPasswordResetRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/password/reset/confirm", "POST")
type ConfirmAccountPasswordResetRequest struct {
	RequestBase
	Token       string `json:"token"`
	NewPassword string `json:"newPassword"`
}

func (ConfirmAccountPasswordResetRequest) CreateResponse() (r EmptyResponse) { return }
func (ConfirmAccountPasswordResetRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/account/userauth/has-passkey", "POST")
// @DataContract
type AccountHasPasskeyRequest struct {
	RequestBase
	// @DataMember
	Email string `json:"email"`
}

func (AccountHasPasskeyRequest) CreateResponse() (r AccountPasskeyOkResponse) { return }
func (AccountHasPasskeyRequest) HttpMethod() string                           { return "POST" }

// @Route("/{version}/account/userauth/email/start-verification", "POST")
// @DataContract
type AccountStartEmailVerificationRequest struct {
	RequestBase
	// @DataMember
	Email string `json:"email"`
}

func (AccountStartEmailVerificationRequest) CreateResponse() (r AccountPasskeyOkResponse) { return }
func (AccountStartEmailVerificationRequest) HttpMethod() string                           { return "POST" }

// @Route("/{version}/account/userauth/email/confirm-verification", "POST")
// @DataContract
type AccountConfirmEmailVerificationRequest struct {
	RequestBase
	// @DataMember
	Email string `json:"email"`
	// @DataMember
	Code string `json:"code"`
}

func (AccountConfirmEmailVerificationRequest) CreateResponse() (r AccountPasskeyVerificationTokenResponse) {
	return
}
func (AccountConfirmEmailVerificationRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/userauth/passkey/registration-options", "POST")
// @DataContract
type AccountPasskeyRegistrationOptionsRequest struct {
	RequestBase
	// @DataMember
	VerificationToken string `json:"verificationToken"`
}

func (AccountPasskeyRegistrationOptionsRequest) CreateResponse() (r AccountPasskeyCeremonyOptionsResponse) {
	return
}
func (AccountPasskeyRegistrationOptionsRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/userauth/passkey/verify-registration", "POST")
// @DataContract
type AccountVerifyPasskeyRegistrationRequest struct {
	RequestBase
	// @DataMember
	VerificationToken string `json:"verificationToken"`
	// @DataMember
	CeremonyId string `json:"ceremonyId"`
	// @DataMember
	AttestationResponse string `json:"attestationResponse"`
	// @DataMember
	FriendlyName *string `json:"friendlyName,omitempty"`
}

func (AccountVerifyPasskeyRegistrationRequest) CreateResponse() (r AccountPasskeyAuthTokensResponse) {
	return
}
func (AccountVerifyPasskeyRegistrationRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/userauth/passkey/authentication-options", "POST")
// @DataContract
type AccountPasskeyAuthenticationOptionsRequest struct {
	RequestBase
	// @DataMember
	Email string `json:"email"`
}

func (AccountPasskeyAuthenticationOptionsRequest) CreateResponse() (r AccountPasskeyCeremonyOptionsResponse) {
	return
}
func (AccountPasskeyAuthenticationOptionsRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/userauth/passkey/verify-authentication", "POST")
// @DataContract
type AccountVerifyPasskeyAuthenticationRequest struct {
	RequestBase
	// @DataMember
	CeremonyId string `json:"ceremonyId"`
	// @DataMember
	AssertionResponse string `json:"assertionResponse"`
}

func (AccountVerifyPasskeyAuthenticationRequest) CreateResponse() (r AccountPasskeyAuthTokensResponse) {
	return
}
func (AccountVerifyPasskeyAuthenticationRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/userauth/passkeys", "GET")
// @DataContract
type ListAccountPasskeysRequest struct {
	RequestBase
}

func (ListAccountPasskeysRequest) CreateResponse() (r AccountPasskeyListResponse) { return }
func (ListAccountPasskeysRequest) HttpMethod() string                             { return "GET" }

// @Route("/{version}/account/userauth/passkeys/{CredentialId}/rename", "POST")
// @DataContract
type RenameAccountPasskeyRequest struct {
	RequestBase
	// @DataMember
	CredentialId string `json:"credentialId"`
	// @DataMember
	FriendlyName string `json:"friendlyName"`
}

func (RenameAccountPasskeyRequest) CreateResponse() (r AccountPasskeyOkResponse) { return }
func (RenameAccountPasskeyRequest) HttpMethod() string                           { return "POST" }

// @Route("/{version}/account/userauth/passkeys/{CredentialId}/revoke", "POST")
// @DataContract
type RevokeAccountPasskeyRequest struct {
	RequestBase
	// @DataMember
	CredentialId string `json:"credentialId"`
}

func (RevokeAccountPasskeyRequest) CreateResponse() (r AccountPasskeyOkResponse) { return }
func (RevokeAccountPasskeyRequest) HttpMethod() string                           { return "POST" }

// @Route("/{version}/account/userauth/passkey/enrollment-options", "POST")
// @DataContract
type AccountPasskeyEnrollmentOptionsRequest struct {
	RequestBase
}

func (AccountPasskeyEnrollmentOptionsRequest) CreateResponse() (r AccountPasskeyCeremonyOptionsResponse) {
	return
}
func (AccountPasskeyEnrollmentOptionsRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/userauth/passkey/verify-enrollment", "POST")
// @DataContract
type AccountVerifyPasskeyEnrollmentRequest struct {
	RequestBase
	// @DataMember
	CeremonyId string `json:"ceremonyId"`
	// @DataMember
	AttestationResponse string `json:"attestationResponse"`
	// @DataMember
	FriendlyName *string `json:"friendlyName,omitempty"`
}

func (AccountVerifyPasskeyEnrollmentRequest) CreateResponse() (r AccountPasskeyEnrollmentResponse) {
	return
}
func (AccountVerifyPasskeyEnrollmentRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/account/emails/onboarding/{Token}", "GET")
// @Route("/v3/v3/account/emails/onboarding/{Token}", "GET")
// @DataContract
type OpenOnboardingEmailsLink struct {
	RequestBase
	// @DataMember
	Token string `json:"token"`
}

func (OpenOnboardingEmailsLink) CreateResponse() (r OnboardingEmailsResponse) { return }
func (OpenOnboardingEmailsLink) HttpMethod() string                           { return "GET" }

// @Route("/{version}/account/emails/onboarding/{Token}", "POST")
// @Route("/v3/v3/account/emails/onboarding/{Token}", "POST")
// @DataContract
type UseOnboardingEmailsLink struct {
	RequestBase
	// @DataMember
	Token string `json:"token"`
	// @DataMember
	Action *string `json:"action,omitempty"`
}

func (UseOnboardingEmailsLink) CreateResponse() (r OnboardingEmailsResponse) { return }
func (UseOnboardingEmailsLink) HttpMethod() string                           { return "POST" }

// @Route("/{version}/account/me/email-preferences", "GET")
type GetMyEmailPreferences struct {
	RequestBase
}

func (GetMyEmailPreferences) CreateResponse() (r MyEmailPreferencesResponse) { return }
func (GetMyEmailPreferences) HttpMethod() string                             { return "GET" }

// @Route("/{version}/account/me/email-preferences", "PUT")
// @DataContract
type UpdateMyEmailPreferencesRequest struct {
	RequestBase
	/** @description "Getting started tips": the onboarding e-mails. Leave out to keep it as it is. */
	// @DataMember
	// @ApiMember(Description="\"Getting started tips\": the onboarding e-mails. Leave out to keep it as it is.")
	GettingStartedTips *bool `json:"gettingStartedTips,omitempty"`
	/** @description "News and offers": product news and offers. Leave out to keep it as it is. */
	// @DataMember
	// @ApiMember(Description="\"News and offers\": product news and offers. Leave out to keep it as it is.")
	NewsAndOffers *bool `json:"newsAndOffers,omitempty"`
}

func (UpdateMyEmailPreferencesRequest) CreateResponse() (r MyEmailPreferencesResponse) { return }
func (UpdateMyEmailPreferencesRequest) HttpMethod() string                             { return "PUT" }

// @Route("/{version}/account/me", "GET")
type GetMyAccountUserProfile struct {
	RequestBase
}

func (GetMyAccountUserProfile) CreateResponse() (r GetMyAccountUserProfileResponse) { return }
func (GetMyAccountUserProfile) HttpMethod() string                                  { return "GET" }

// @Route("/{version}/account/me/phone", "PUT")
// @DataContract
type UpdateMyAccountUserPhone struct {
	RequestBase
	/** @description Your phone number in E.164 format (+ and the country code, then digits, e.g. +37060000000). Empty clears it. Used by "Account users" SMS campaigns. */
	// @DataMember
	// @ApiMember(Description="Your phone number in E.164 format (+ and the country code, then digits, e.g. +37060000000). Empty clears it. Used by \"Account users\" SMS campaigns.")
	Phone *string `json:"phone,omitempty"`
}

func (UpdateMyAccountUserPhone) CreateResponse() (r EmptyResponse) { return }
func (UpdateMyAccountUserPhone) HttpMethod() string                { return "PUT" }

// @Route("/{version}/account/ai/service-users", "POST")
type CreateAiServiceUserRequest struct {
	RequestBase
	/** @description A name people recognise, e.g. "Claude Code on my laptop". */
	// @ApiMember(Description="A name people recognise, e.g. \"Claude Code on my laptop\".", IsRequired=true)
	Name string `json:"name"`
	/** @description Account role ids (acc_…_nr_…) to give, built-in or custom. At least one role in total (account or project). */
	// @ApiMember(Description="Account role ids (acc_…_nr_…) to give, built-in or custom. At least one role in total (account or project).")
	AccountRoleIds []string `json:"accountRoleIds,omitempty"`
	/** @description Project roles to give: [{ projectId, roleIds: [pr_…_nr_…] }]. Without an account role the service user is pinned to these projects. */
	// @ApiMember(Description="Project roles to give: [{ projectId, roleIds: [pr_…_nr_…] }]. Without an account role the service user is pinned to these projects.")
	ProjectRoles []AiProjectRoleIdsDto `json:"projectRoles,omitempty"`
	/** @description Optional "Applies in" per role (N41): [{ roleId, environments: ["TEST"] }]. A role given here applies only in those environments (requests in another environment get 403 CM-ERRORS-MEMBERSHIP-041). No entry or an empty list = every environment. */
	// @ApiMember(Description="Optional \"Applies in\" per role (N41): [{ roleId, environments: [\"TEST\"] }]. A role given here applies only in those environments (requests in another environment get 403 CM-ERRORS-MEMBERSHIP-041). No entry or an empty list = every environment.")
	RoleEnvironments []RoleEnvironmentsDto `json:"roleEnvironments,omitempty"`
}

func (CreateAiServiceUserRequest) CreateResponse() (r CreateAiServiceUserResponse) { return }
func (CreateAiServiceUserRequest) HttpMethod() string                              { return "POST" }

// @Route("/{version}/account/ai/service-users", "GET")
type ListAiServiceUsersRequest struct {
	RequestBase
}

func (ListAiServiceUsersRequest) CreateResponse() (r ListAiServiceUsersResponse) { return }
func (ListAiServiceUsersRequest) HttpMethod() string                             { return "GET" }

// @Route("/{version}/account/ai/service-users/{Id}/keys", "POST")
type RotateAiServiceUserKeyRequest struct {
	RequestBase
	/** @description The service user id (aisu_…). */
	// @ApiMember(Description="The service user id (aisu_…).", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional key id (aisk_…) to revoke in the same change — a rotation. */
	// @ApiMember(Description="Optional key id (aisk_…) to revoke in the same change — a rotation.")
	RevokeKeyId *string `json:"revokeKeyId,omitempty"`
}

func (RotateAiServiceUserKeyRequest) CreateResponse() (r RotateAiServiceUserKeyResponse) { return }
func (RotateAiServiceUserKeyRequest) HttpMethod() string                                 { return "POST" }

// @Route("/{version}/account/ai/service-users/{Id}/keys/{KeyId}", "DELETE")
type RevokeAiServiceUserKeyRequest struct {
	RequestBase
	/** @description The service user id (aisu_…). */
	// @ApiMember(Description="The service user id (aisu_…).", IsRequired=true)
	Id string `json:"id"`
	/** @description The key id (aisk_…) to revoke. */
	// @ApiMember(Description="The key id (aisk_…) to revoke.", IsRequired=true)
	KeyId string `json:"keyId"`
}

func (RevokeAiServiceUserKeyRequest) CreateResponse() (r EmptyResponse) { return }
func (RevokeAiServiceUserKeyRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/account/ai/service-users/{Id}", "PUT")
type UpdateAiServiceUserRequest struct {
	RequestBase
	/** @description The service user id (aisu_…). */
	// @ApiMember(Description="The service user id (aisu_…).", IsRequired=true)
	Id string `json:"id"`
	/** @description The new name, unique in the account, e.g. "Claude Code on my laptop". */
	// @ApiMember(Description="The new name, unique in the account, e.g. \"Claude Code on my laptop\".", IsRequired=true)
	Name string `json:"name"`
}

func (UpdateAiServiceUserRequest) CreateResponse() (r EmptyResponse) { return }
func (UpdateAiServiceUserRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/account/ai/service-users/{Id}", "DELETE")
type DeleteAiServiceUserRequest struct {
	RequestBase
	/** @description The service user id (aisu_…). */
	// @ApiMember(Description="The service user id (aisu_…).", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteAiServiceUserRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteAiServiceUserRequest) HttpMethod() string                { return "DELETE" }

/** @description Import users with their existing password hashes */
// @Route("/{version}/membership/users/import", "POST")
// @Api(Description="Import users with their existing password hashes")
type ImportUsersRequest struct {
	CodeMashRequestBase
	/** @description True = check every row and write nothing. False = write. Empty = true (check only, write nothing). */
	// @ApiMember(Description="True = check every row and write nothing. False = write. Empty = true (check only, write nothing).")
	DryRun *bool `json:"dryRun,omitempty"`
	/** @description True = do not add the project's default roles (as 'ignoreUserRegistersAsRole' on registration). */
	// @ApiMember(Description="True = do not add the project's default roles (as 'ignoreUserRegistersAsRole' on registration).")
	IgnoreDefaultRoles bool `json:"ignoreDefaultRoles,omitempty"`
	/** @description The users to import, 1 to 1000 per request. */
	// @ApiMember(Description="The users to import, 1 to 1000 per request.", IsRequired=true)
	Users []ImportUserRowDto `json:"users"`
}

func (ImportUsersRequest) CreateResponse() (r ImportUsersResponse) { return }
func (ImportUsersRequest) HttpMethod() string                      { return "POST" }

/** @description Repair project logins stored without a project id */
// @Route("/{version}/membership/users/repair-logins", "POST")
// @Api(Description="Repair project logins stored without a project id")
type RepairLoginProjectIdsRequest struct {
	CodeMashRequestBase
	/** @description True = only count what would change. False = write. Empty = true (only count). */
	// @ApiMember(Description="True = only count what would change. False = write. Empty = true (only count).")
	DryRun *bool `json:"dryRun,omitempty"`
}

func (RepairLoginProjectIdsRequest) CreateResponse() (r RepairLoginProjectIdsResponse) { return }
func (RepairLoginProjectIdsRequest) HttpMethod() string                                { return "POST" }

/** @description Membership */
// @Route("/{version}/membership/users/{Id}/api-keys", "POST")
// @Api(Description="Membership")
// @DataContract
type IssueServiceUserApiKeyRequest struct {
	CodeMashRequestBase
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Scopes []string `json:"scopes,omitempty"`
	// @DataMember
	ExpiresInDays *int `json:"expiresInDays,omitempty"`
	// @DataMember
	Notes *string `json:"notes,omitempty"`
}

func (IssueServiceUserApiKeyRequest) CreateResponse() (r IssueServiceUserApiKeyResponse) { return }
func (IssueServiceUserApiKeyRequest) HttpMethod() string                                 { return "POST" }

/** @description Membership */
// @Route("/{version}/membership/users/{Id}/api-keys", "GET")
// @Api(Description="Membership")
// @DataContract
type ListServiceUserApiKeysRequest struct {
	CodeMashRequestBase
	/** @description The service user's auth id. */
	// @DataMember
	// @ApiMember(Description="The service user's auth id.", IsRequired=true)
	Id string `json:"id"`
}

func (ListServiceUserApiKeysRequest) CreateResponse() (r ListServiceUserApiKeysResponse) { return }
func (ListServiceUserApiKeysRequest) HttpMethod() string                                 { return "GET" }

/** @description Membership */
// @Route("/{version}/membership/users/{Id}/api-keys/{KeyId}", "DELETE")
// @Api(Description="Membership")
// @DataContract
type DeleteServiceUserApiKeyRequest struct {
	CodeMashRequestBase
	/** @description The service user's auth id. */
	// @DataMember
	// @ApiMember(Description="The service user's auth id.", IsRequired=true)
	Id string `json:"id"`
	/** @description The key id to delete, from list_service_user_api_keys. */
	// @DataMember
	// @ApiMember(Description="The key id to delete, from list_service_user_api_keys.", IsRequired=true)
	KeyId int `json:"keyId"`
}

func (DeleteServiceUserApiKeyRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteServiceUserApiKeyRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/membership/triggers/{triggerId}", "DELETE")
// @DataContract
type DeleteMembershipTrigger struct {
	DeleteTrigger
}

func (DeleteMembershipTrigger) CreateResponse() (r EmptyResponse) { return }
func (DeleteMembershipTrigger) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/membership/triggers/{triggerId}/disable", "PATCH")
// @DataContract
type DisableMembershipTrigger struct {
	DisableTrigger
}

func (DisableMembershipTrigger) CreateResponse() (r EmptyResponse) { return }
func (DisableMembershipTrigger) HttpMethod() string                { return "PATCH" }

// @Route("/{version}/membership/triggers/{triggerId}/enable", "PATCH")
// @DataContract
type EnableMembershipTrigger struct {
	EnableTrigger
}

func (EnableMembershipTrigger) CreateResponse() (r EmptyResponse) { return }
func (EnableMembershipTrigger) HttpMethod() string                { return "PATCH" }

/** @description Gets membership trigger by specified Id */
// @Route("/{version}/membership/triggers/{id}", "GET")
// @Api(Description="Gets membership trigger by specified Id")
type GetMembershipTrigger struct {
	GetTrigger
}

func (GetMembershipTrigger) CreateResponse() (r GetMembershipTriggerResponse) { return }
func (GetMembershipTrigger) HttpMethod() string                               { return "GET" }

/** @description Gets membership triggers */
// @Route("/{version}/membership/triggers", "GET")
// @Api(Description="Gets membership triggers")
type GetMembershipTriggers struct {
	GetTriggers
}

func (GetMembershipTriggers) CreateResponse() (r GetMembershipTriggersResponse) { return }
func (GetMembershipTriggers) HttpMethod() string                                { return "GET" }

/** @description Lists the values each membership trigger event carries, by name, for token bindings. */
// @Route("/{version}/membership/triggers/event-values", "GET")
// @Api(Description="Lists the values each membership trigger event carries, by name, for token bindings.")
type GetMembershipTriggerEventValues struct {
	CodeMashRequestBase
}

func (GetMembershipTriggerEventValues) CreateResponse() (r GetMembershipTriggerEventValuesResponse) {
	return
}
func (GetMembershipTriggerEventValues) HttpMethod() string { return "GET" }

// @Route("/{version}/membership/triggers", "POST")
// @DataContract
type SaveMembershipTrigger struct {
	SaveTrigger
}

func (SaveMembershipTrigger) CreateResponse() (r IdResponse) { return }
func (SaveMembershipTrigger) HttpMethod() string             { return "POST" }

/** @description Create a new custom role for project. */
// @Route("/{version}/membership/roles", "POST")
// @Api(Description="Create a new custom role for project.")
type CreateRole struct {
	CodeMashRequestBase
	/** @description Display name of the new role, unique within the project. */
	// @ApiMember(Description="Display name of the new role, unique within the project.", IsRequired=true)
	RoleName    string  `json:"roleName"`
	Description *string `json:"description,omitempty"`
	/** @description Policy ids to attach. These are OPAQUE ids from get_policies (e.g. 'pol_3kJ9xJ2mQ0aBcDeFgHiJk') — NEVER invent them or guess from a policy name. Omit this to create a role with no policies and attach them later. */
	// @ApiMember(Description="Policy ids to attach. These are OPAQUE ids from get_policies (e.g. 'pol_3kJ9xJ2mQ0aBcDeFgHiJk') — NEVER invent them or guess from a policy name. Omit this to create a role with no policies and attach them later.")
	Policies []string `json:"policies,omitempty"`
}

func (CreateRole) CreateResponse() (r IdResponse) { return }
func (CreateRole) HttpMethod() string             { return "POST" }

/** @description Deletes custom role from project. */
// @Route("/{version}/membership/roles", "DELETE")
// @Api(Description="Deletes custom role from project.")
type DeleteRole struct {
	CodeMashRequestBase
	/** @description Id of the role to delete, from get_roles. */
	// @ApiMember(Description="Id of the role to delete, from get_roles.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteRole) CreateResponse() (r EmptyResponse) { return }
func (DeleteRole) HttpMethod() string                { return "DELETE" }

/** @description Gets project role details. */
// @Route("/{version}/membership/roles/{Id}", "GET")
// @Api(Description="Gets project role details.")
type GetRole struct {
	CodeMashRequestBase
	/** @description Role id from get_roles. */
	// @ApiMember(Description="Role id from get_roles.", IsRequired=true)
	Id string `json:"id"`
}

func (GetRole) CreateResponse() (r GetRoleResponse) { return }
func (GetRole) HttpMethod() string                  { return "GET" }

/** @description Gets project roles. */
// @Route("/{version}/membership/roles", "GET")
// @Api(Description="Gets project roles.")
type GetRoles struct {
	CodeMashRequestBase
}

func (GetRoles) CreateResponse() (r GetRolesResponse) { return }
func (GetRoles) HttpMethod() string                   { return "GET" }

/** @description Updates role policies */
// @Route("/{version}/membership/roles", "PATCH")
// @Api(Description="Updates role policies")
type UpdateRolePolicies struct {
	CodeMashRequestBase
	/** @description Id of the role to update, from get_roles. */
	// @ApiMember(Description="Id of the role to update, from get_roles.", IsRequired=true)
	Id string `json:"id"`
	/** @description The role's name — required; resend the current name to keep it. */
	// @ApiMember(Description="The role's name — required; resend the current name to keep it.", IsRequired=true)
	RoleName    string  `json:"roleName"`
	Description *string `json:"description,omitempty"`
	/** @description The complete new list of attached policy ids (full replacement), opaque ids from get_policies (e.g. 'pol_3kJ9xJ2mQ0aBcDeFgHiJk') — never invent or guess them. */
	// @ApiMember(Description="The complete new list of attached policy ids (full replacement), opaque ids from get_policies (e.g. 'pol_3kJ9xJ2mQ0aBcDeFgHiJk') — never invent or guess them.")
	Policies []string `json:"policies,omitempty"`
}

func (UpdateRolePolicies) CreateResponse() (r EmptyResponse) { return }
func (UpdateRolePolicies) HttpMethod() string                { return "PATCH" }

/** @description Create a new custom policy for project. */
// @Route("/{version}/membership/policies", "POST")
// @Api(Description="Create a new custom policy for project.")
type CreatePolicy struct {
	CodeMashRequestBase
	/** @description Display name of the new policy, unique within the project. */
	// @ApiMember(Description="Display name of the new policy, unique within the project.", IsRequired=true)
	PolicyName string `json:"policyName"`
	/** @description Optional human-readable description of what the policy grants. */
	// @ApiMember(Description="Optional human-readable description of what the policy grants.")
	Description *string `json:"description,omitempty"`
	/** @description AWS-IAM-style policy document as a raw JSON string (an object with a permission statement list) matching PolicyDocument.schema.json. Malformed or invalid documents are rejected before any change is made. */
	// @ApiMember(Description="AWS-IAM-style policy document as a raw JSON string (an object with a permission statement list) matching PolicyDocument.schema.json. Malformed or invalid documents are rejected before any change is made.")
	PolicyDocumentJson *string `json:"policyDocumentJson,omitempty"`
}

func (CreatePolicy) CreateResponse() (r IdResponse) { return }
func (CreatePolicy) HttpMethod() string             { return "POST" }

/** @description Deletes custom policy from project. */
// @Route("/{version}/membership/policies", "DELETE")
// @Api(Description="Deletes custom policy from project.")
type DeletePolicy struct {
	CodeMashRequestBase
	/** @description Public policy id, e.g. 'pol_database-read', from get_policies. */
	// @ApiMember(Description="Public policy id, e.g. 'pol_database-read', from get_policies.", IsRequired=true)
	Id string `json:"id"`
}

func (DeletePolicy) CreateResponse() (r EmptyResponse) { return }
func (DeletePolicy) HttpMethod() string                { return "DELETE" }

/** @description Gets project policy details. */
// @Route("/{version}/membership/policies/{Id}", "GET")
// @Api(Description="Gets project policy details.")
type GetPolicy struct {
	CodeMashRequestBase
	/** @description Public policy id, e.g. 'pol_database-read', from get_policies. */
	// @ApiMember(Description="Public policy id, e.g. 'pol_database-read', from get_policies.", IsRequired=true)
	Id string `json:"id"`
}

func (GetPolicy) CreateResponse() (r GetPolicyResponse) { return }
func (GetPolicy) HttpMethod() string                    { return "GET" }

/** @description Gets project policies. */
// @Route("/{version}/membership/policies", "GET")
// @Api(Description="Gets project policies.")
type GetPolicies struct {
	CodeMashRequestBase
}

func (GetPolicies) CreateResponse() (r GetPoliciesResponse) { return }
func (GetPolicies) HttpMethod() string                      { return "GET" }

/** @description Updates a custom policy for project. */
// @Route("/{version}/membership/policies", "PUT")
// @Api(Description="Updates a custom policy for project.")
type UpdatePolicy struct {
	CodeMashRequestBase
	/** @description Public policy id, e.g. 'pol_database-read', from get_policies. */
	// @ApiMember(Description="Public policy id, e.g. 'pol_database-read', from get_policies.", IsRequired=true)
	Id string `json:"id"`
	/** @description The policy's name — required; resend the current name to keep it. */
	// @ApiMember(Description="The policy's name — required; resend the current name to keep it.", IsRequired=true)
	PolicyName string `json:"policyName"`
	/** @description Optional human-readable description of what the policy grants. */
	// @ApiMember(Description="Optional human-readable description of what the policy grants.")
	Description *string `json:"description,omitempty"`
	/** @description AWS-IAM-style policy document as a raw JSON string (an object with a permission statement list) matching PolicyDocument.schema.json — this is a FULL replacement of the policy's current permissions. */
	// @ApiMember(Description="AWS-IAM-style policy document as a raw JSON string (an object with a permission statement list) matching PolicyDocument.schema.json — this is a FULL replacement of the policy's current permissions.")
	PolicyDocumentJson *string `json:"policyDocumentJson,omitempty"`
}

func (UpdatePolicy) CreateResponse() (r IdResponse) { return }
func (UpdatePolicy) HttpMethod() string             { return "PUT" }

/** @description Gets the project's passkey authentication settings. */
// @Route("/{version}/membership/passkey/settings", "GET")
// @Api(Description="Gets the project's passkey authentication settings.")
type GetPasskeySettings struct {
	CodeMashRequestBase
}

func (GetPasskeySettings) CreateResponse() (r GetPasskeySettingsResponse) { return }
func (GetPasskeySettings) HttpMethod() string                             { return "GET" }

/** @description Saves the project's passkey authentication settings. */
// @Route("/{version}/membership/passkey/settings", "POST")
// @Api(Description="Saves the project's passkey authentication settings.")
type SavePasskeySettings struct {
	CodeMashRequestBase
	/** @description Whether the email + passkey sign-in flow is enabled for the project. */
	// @ApiMember(Description="Whether the email + passkey sign-in flow is enabled for the project.")
	Enabled bool `json:"enabled,omitempty"`
	/** @description Email verification code lifetime, in minutes. Allowed range: 3-15. */
	// @ApiMember(Description="Email verification code lifetime, in minutes. Allowed range: 3-15.")
	CodeTtlMinutes int `json:"codeTtlMinutes,omitempty"`
	/** @description Maximum passkeys a single user may register. Allowed range: 1-20. */
	// @ApiMember(Description="Maximum passkeys a single user may register. Allowed range: 1-20.")
	MaxCredentialsPerUser int `json:"maxCredentialsPerUser,omitempty"`
	/** @description Number of recovery codes generated at signup. Allowed range: 5-20. */
	// @ApiMember(Description="Number of recovery codes generated at signup. Allowed range: 5-20.")
	RecoveryCodeCount int `json:"recoveryCodeCount,omitempty"`
	/** @description Whether recovery codes are generated automatically at signup. Empty = true (generated). */
	// @ApiMember(Description="Whether recovery codes are generated automatically at signup. Empty = true (generated).")
	GenerateRecoveryCodesAtSignup *bool `json:"generateRecoveryCodesAtSignup,omitempty"`
	/** @description Accepted authenticator types: 'Any', 'Platform', or 'CrossPlatform'. */
	// @ApiMember(Description="Accepted authenticator types: 'Any', 'Platform', or 'CrossPlatform'.")
	AuthenticatorAttachment string `json:"authenticatorAttachment"`
	/** @description Per-project opt-in for magic-link account recovery (off by default). */
	// @ApiMember(Description="Per-project opt-in for magic-link account recovery (off by default).")
	AllowMagicLinkRecovery bool `json:"allowMagicLinkRecovery,omitempty"`
	/** @description Absolute refresh-token lifetime, in days. Allowed range: 7-90. */
	// @ApiMember(Description="Absolute refresh-token lifetime, in days. Allowed range: 7-90.")
	RefreshTokenTtlDays int `json:"refreshTokenTtlDays,omitempty"`
	/** @description Optional explicit WebAuthn RP-ID — a bare DNS host (e.g. 'app.example.com', no scheme/port/path). Leave null/empty to derive it from the project's CORS origins. WARNING: changing this value invalidates every existing passkey on the project — set it once before going live and avoid changing it afterward. */
	// @ApiMember(Description="Optional explicit WebAuthn RP-ID — a bare DNS host (e.g. 'app.example.com', no scheme/port/path). Leave null/empty to derive it from the project's CORS origins. WARNING: changing this value invalidates every existing passkey on the project — set it once before going live and avoid changing it afterward.")
	RpId *string `json:"rpId,omitempty"`
}

func (SavePasskeySettings) CreateResponse() (r EmptyResponse) { return }
func (SavePasskeySettings) HttpMethod() string                { return "POST" }

// @Route("/{version}/membership/integrations/{Id}", "DELETE")
type DeleteMembershipIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Integration id, from get_membership_integrations. */
	// @ApiMember(Description="Integration id, from get_membership_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteMembershipIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteMembershipIntegrationRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/membership/integrations/{Id}/disable", "PUT")
type DisableMembershipIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Integration id, from get_membership_integrations. */
	// @ApiMember(Description="Integration id, from get_membership_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisableMembershipIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableMembershipIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/membership/integrations/{Id}/enable", "PUT")
type EnableMembershipIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Integration id, from get_membership_integrations. */
	// @ApiMember(Description="Integration id, from get_membership_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnableMembershipIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableMembershipIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/membership/integrations/{id}", "GET")
type GetMembershipIntegration struct {
	CodeMashRequestBase
	/** @description Integration id, from get_membership_integrations. */
	// @ApiMember(Description="Integration id, from get_membership_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (GetMembershipIntegration) CreateResponse() (r GetMembershipIntegrationResponse) { return }
func (GetMembershipIntegration) HttpMethod() string                                   { return "GET" }

// @Route("/{version}/membership/integrations", "GET")
type GetMembershipIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetMembershipIntegrations) CreateResponse() (r GetMembershipIntegrationsResponse) { return }
func (GetMembershipIntegrations) HttpMethod() string                                    { return "GET" }

// @Route("/{version}/membership/integrations", "POST")
// @DataContract
type SaveMembershipIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveMembershipIntegration) CreateResponse() (r IdResponse) { return }
func (SaveMembershipIntegration) HttpMethod() string             { return "POST" }

/** @description Lists the execution identities (project service users) of an environment. */
// @Route("/{version}/membership/execution-identities", "GET")
// @Api(Description="Lists the execution identities (project service users) of an environment.")
type GetExecutionIdentitiesRequest struct {
	CodeMashRequestBase
}

func (GetExecutionIdentitiesRequest) CreateResponse() (r GetExecutionIdentitiesResponse) { return }
func (GetExecutionIdentitiesRequest) HttpMethod() string                                 { return "GET" }

/** @description Creates an execution identity: a project service user with roles, in one call. */
// @Route("/{version}/membership/execution-identities", "POST")
// @Api(Description="Creates an execution identity: a project service user with roles, in one call.")
type CreateExecutionIdentityRequest struct {
	CodeMashRequestBase
	/** @description Display name of the identity, e.g. 'Orders bot'. */
	// @ApiMember(Description="Display name of the identity, e.g. 'Orders bot'.", IsRequired=true)
	Name string `json:"name"`
	/** @description Roles to give: role ids (pr_…_nr_…) or role names from GET membership/roles. */
	// @ApiMember(Description="Roles to give: role ids (pr_…_nr_…) or role names from GET membership/roles.")
	RoleIds []string `json:"roleIds"`
}

func (CreateExecutionIdentityRequest) CreateResponse() (r IdResponse) { return }
func (CreateExecutionIdentityRequest) HttpMethod() string             { return "POST" }

/** @description Gets the project's membership authorization (role-assignment) settings. */
// @Route("/{version}/membership/authorization", "GET")
// @Api(Description="Gets the project's membership authorization (role-assignment) settings.")
type GetAuthorizationSettings struct {
	CodeMashRequestBase
}

func (GetAuthorizationSettings) CreateResponse() (r GetAuthorizationSettingsResponse) { return }
func (GetAuthorizationSettings) HttpMethod() string                                   { return "GET" }

/** @description Lists the tokens of a membership e-mail template and how each one gets its value. */
// @Route("/{version}/membership/settings/email-bindings", "GET")
// @Api(Description="Lists the tokens of a membership e-mail template and how each one gets its value.")
type GetMembershipEmailBindings struct {
	CodeMashRequestBase
	/** @description Welcome, Verification, PasswordReset, Invitation, Deactivation, LoginAlert or PasswordChanged. */
	// @ApiMember(Description="Welcome, Verification, PasswordReset, Invitation, Deactivation, LoginAlert or PasswordChanged.", IsRequired=true)
	Setting string `json:"setting"`
	/** @description The template to check (tmpl_…). Omit = the template chosen now, else the built-in one. */
	// @ApiMember(Description="The template to check (tmpl_…). Omit = the template chosen now, else the built-in one.")
	TemplateId *string `json:"templateId,omitempty"`
}

func (GetMembershipEmailBindings) CreateResponse() (r GetMembershipEmailBindingsResponse) { return }
func (GetMembershipEmailBindings) HttpMethod() string                                     { return "GET" }

/** @description Updates the project's membership authorization settings. */
// @Route("/{version}/membership/authorization", "PUT")
// @Api(Description="Updates the project's membership authorization settings.")
type UpdateAuthorizationSettings struct {
	CodeMashRequestBase
	/** @description Single-setting change (dashboard tabs), e.g. 'DefaultRegisterRole' with userRegistersAsRole, or 'PasswordComplexity'. Unknown values are refused. Leave empty to change defaultRoles / allowedRegistrationRoles / allowGuestUsers / guestCleanupPeriodDays — only the fields you send change. */
	// @ApiMember(Description="Single-setting change (dashboard tabs), e.g. 'DefaultRegisterRole' with userRegistersAsRole, or 'PasswordComplexity'. Unknown values are refused. Leave empty to change defaultRoles / allowedRegistrationRoles / allowGuestUsers / guestCleanupPeriodDays — only the fields you send change.")
	Setting *string `json:"setting,omitempty"`
	/** @description Role names given to a user who registers without naming roles. Omit = keep; [] = none. */
	// @ApiMember(Description="Role names given to a user who registers without naming roles. Omit = keep; [] = none.")
	DefaultRoles []string `json:"defaultRoles,omitempty"`
	/** @description Role names a user may pick when registering. Omit = keep; [] = none. */
	// @ApiMember(Description="Role names a user may pick when registering. Omit = keep; [] = none.")
	AllowedRegistrationRoles []string `json:"allowedRegistrationRoles,omitempty"`
	/** @description Whether guest (anonymous) users may be created. Omit = keep. When sent, guestCleanupPeriodDays is taken with it (null = never clean up). */
	// @ApiMember(Description="Whether guest (anonymous) users may be created. Omit = keep. When sent, guestCleanupPeriodDays is taken with it (null = never clean up).")
	AllowGuestUsers *bool `json:"allowGuestUsers,omitempty"`
	/** @description Days after which inactive guests are removed; null or 0 = never. Omit both guest fields = keep. */
	// @ApiMember(Description="Days after which inactive guests are removed; null or 0 = never. Omit both guest fields = keep.")
	GuestCleanupPeriodDays      *int     `json:"guestCleanupPeriodDays,omitempty"`
	UserRegistersAsRole         *string  `json:"userRegistersAsRole,omitempty"`
	GuestRegistersAsRole        *string  `json:"guestRegistersAsRole,omitempty"`
	AllowedRegisterRoles        []string `json:"allowedRegisterRoles,omitempty"`
	NeedVerification            bool     `json:"needVerification,omitempty"`
	VerificationEmailTemplate   *string  `json:"verificationEmailTemplate,omitempty"`
	DeactivationEmailTemplate   *string  `json:"deactivationEmailTemplate,omitempty"`
	AllowInviteUsers            bool     `json:"allowInviteUsers,omitempty"`
	AllowDeactivateUsers        bool     `json:"allowDeactivateUsers,omitempty"`
	InviteUserEmailTemplate     *string  `json:"inviteUserEmailTemplate,omitempty"`
	InvitationExpiration        *int     `json:"invitationExpiration,omitempty"`
	EmailVerificationExpiration *int     `json:"emailVerificationExpiration,omitempty"`
	DeactivationExpiration      *int     `json:"deactivationExpiration,omitempty"`
	DefaultSubscribeToNews      bool     `json:"defaultSubscribeToNews,omitempty"`
	/** @description "Email registration": the public register/email route accepts sign-ups. Omit = keep. */
	// @ApiMember(Description="\"Email registration\": the public register/email route accepts sign-ups. Omit = keep.")
	AllowEmailRegistration *bool `json:"allowEmailRegistration,omitempty"`
	/** @description "Invite-only": public sign-up (email and username) is refused; only invitations create users. Omit = keep. */
	// @ApiMember(Description="\"Invite-only\": public sign-up (email and username) is refused; only invitations create users. Omit = keep.")
	InviteOnly *bool `json:"inviteOnly,omitempty"`
	/** @description "Allow anyone to sign up": grants (true) / revokes (false) membership:register on the project's Guest role. Omit = keep. */
	// @ApiMember(Description="\"Allow anyone to sign up\": grants (true) / revokes (false) membership:register on the project's Guest role. Omit = keep.")
	AllowAnyoneToSignUp *bool `json:"allowAnyoneToSignUp,omitempty"`
	/** @description Setting = 'AllowPasswordReset': true = a reset request sends the e-mail, false = it sends nothing (the answer stays the same). */
	// @ApiMember(Description="Setting = 'AllowPasswordReset': true = a reset request sends the e-mail, false = it sends nothing (the answer stays the same).")
	AllowResetPassword *bool `json:"allowResetPassword,omitempty"`
	/** @description Setting = 'PasswordResetTemplate': the project's e-mail template id (tmpl_…); empty = the built-in "Password reset" template. */
	// @ApiMember(Description="Setting = 'PasswordResetTemplate': the project's e-mail template id (tmpl_…); empty = the built-in \"Password reset\" template.")
	ResetPasswordEmailTemplate *string `json:"resetPasswordEmailTemplate,omitempty"`
	/** @description Setting = 'PasswordResetExpiration': how many minutes the reset link works (5–1440); empty = 30. */
	// @ApiMember(Description="Setting = 'PasswordResetExpiration': how many minutes the reset link works (5–1440); empty = 30.")
	ResetPasswordTokenExpiration *int `json:"resetPasswordTokenExpiration,omitempty"`
	/** @description Setting = 'PasswordResetCallback': your own "choose a new password" page (https://…, http only for localhost); the link is it + #token=…. Empty = the portal page. */
	// @ApiMember(Description="Setting = 'PasswordResetCallback': your own \"choose a new password\" page (https://…, http only for localhost); the link is it + #token=…. Empty = the portal page.")
	ResetPasswordCallback *string `json:"resetPasswordCallback,omitempty"`
	/** @description Setting = 'RequireEmailVerification': true = a password sign-in is refused (CM-ERRORS-MEMBERSHIP-USERS-052) until the user opened the verification link. Needs verification e-mails on ('AllowUserVerification'). Default false. */
	// @ApiMember(Description="Setting = 'RequireEmailVerification': true = a password sign-in is refused (CM-ERRORS-MEMBERSHIP-USERS-052) until the user opened the verification link. Needs verification e-mails on ('AllowUserVerification'). Default false.")
	RequireEmailVerification *bool `json:"requireEmailVerification,omitempty"`
	/** @description Setting = 'UserVerificationCallback': your app's "confirm your e-mail" page (https://…, http only for localhost); the link is it + #token=…, and the page confirms the token. Empty = the admin portal page. */
	// @ApiMember(Description="Setting = 'UserVerificationCallback': your app's \"confirm your e-mail\" page (https://…, http only for localhost); the link is it + #token=…, and the page confirms the token. Empty = the admin portal page.")
	VerificationCallback *string `json:"verificationCallback,omitempty"`
	/** @description Setting = 'RegistrationTemplate': the welcome e-mail template id (tmpl_…) of this environment; empty = no welcome e-mail in this environment (a sign-up trigger may send it instead). */
	// @ApiMember(Description="Setting = 'RegistrationTemplate': the welcome e-mail template id (tmpl_…) of this environment; empty = no welcome e-mail in this environment (a sign-up trigger may send it instead).")
	WelcomeEmailTemplate *string `json:"welcomeEmailTemplate,omitempty"`
	/** @description Setting = 'AllowPasswordChangedEmail': true = a password change or a finished reset sends the "Your password was changed" security e-mail (the default), false = it sends nothing. */
	// @ApiMember(Description="Setting = 'AllowPasswordChangedEmail': true = a password change or a finished reset sends the \"Your password was changed\" security e-mail (the default), false = it sends nothing.")
	AllowPasswordChangedEmail *bool `json:"allowPasswordChangedEmail,omitempty"`
	/** @description Setting = 'PasswordChangedTemplate': the "Password changed" e-mail template id (tmpl_…) of this environment; empty = the built-in "Password changed" template. */
	// @ApiMember(Description="Setting = 'PasswordChangedTemplate': the \"Password changed\" e-mail template id (tmpl_…) of this environment; empty = the built-in \"Password changed\" template.")
	PasswordChangedEmailTemplate *string `json:"passwordChangedEmailTemplate,omitempty"`
	/** @description With a template setting (RegistrationTemplate, PasswordResetTemplate, UserInvitationTemplate, UserVerificationTemplate, UserDeactivationTemplate, PasswordChangedTemplate) or Setting = 'EmailBindings': the values of the template's tokens Norbix does not fill (GET membership/settings/email-bindings lists them). Omit = keep the stored ones; the save is refused while a token has no value. */
	// @ApiMember(Description="With a template setting (RegistrationTemplate, PasswordResetTemplate, UserInvitationTemplate, UserVerificationTemplate, UserDeactivationTemplate, PasswordChangedTemplate) or Setting = 'EmailBindings': the values of the template's tokens Norbix does not fill (GET membership/settings/email-bindings lists them). Omit = keep the stored ones; the save is refused while a token has no value.")
	Bindings []MembershipTokenBindingDto `json:"bindings,omitempty"`
	/** @description Setting = 'EmailBindings': which e-mail the bindings are for (Welcome, Verification, PasswordReset, Invitation, Deactivation, LoginAlert, PasswordChanged). */
	// @ApiMember(Description="Setting = 'EmailBindings': which e-mail the bindings are for (Welcome, Verification, PasswordReset, Invitation, Deactivation, LoginAlert, PasswordChanged).")
	BindingsEvent  *string `json:"bindingsEvent,omitempty"`
	MinLength      int     `json:"minLength,omitempty"`
	MaxLength      *int    `json:"maxLength,omitempty"`
	MinNumbers     *int    `json:"minNumbers,omitempty"`
	MaxNumbers     *int    `json:"maxNumbers,omitempty"`
	MinUpper       *int    `json:"minUpper,omitempty"`
	MaxUpper       *int    `json:"maxUpper,omitempty"`
	MinLower       *int    `json:"minLower,omitempty"`
	MaxLower       *int    `json:"maxLower,omitempty"`
	MinSpecial     *int    `json:"minSpecial,omitempty"`
	MaxSpecial     *int    `json:"maxSpecial,omitempty"`
	AllowedSpecial *string `json:"allowedSpecial,omitempty"`
}

func (UpdateAuthorizationSettings) CreateResponse() (r EmptyResponse) { return }
func (UpdateAuthorizationSettings) HttpMethod() string                { return "PUT" }

/** @description Updates the project's membership password complexity policy. */
// @Route("/{version}/membership/authorization/password-complexity", "PUT")
// @Api(Description="Updates the project's membership password complexity policy.")
type UpdatePasswordComplexity struct {
	CodeMashRequestBase
	/** @description Minimum password length. Default 6 — the rule a project uses when it stores none. */
	// @ApiMember(Description="Minimum password length. Default 6 — the rule a project uses when it stores none.")
	MinLength int `json:"minLength,omitempty"`
	/** @description Maximum password length, if capped. */
	// @ApiMember(Description="Maximum password length, if capped.")
	MaxLength *int `json:"maxLength,omitempty"`
	/** @description Minimum number of numeric characters required. */
	// @ApiMember(Description="Minimum number of numeric characters required.")
	MinNumbers *int `json:"minNumbers,omitempty"`
	/** @description Maximum number of numeric characters allowed. */
	// @ApiMember(Description="Maximum number of numeric characters allowed.")
	MaxNumbers *int `json:"maxNumbers,omitempty"`
	/** @description Minimum number of uppercase characters required. */
	// @ApiMember(Description="Minimum number of uppercase characters required.")
	MinUpper *int `json:"minUpper,omitempty"`
	/** @description Maximum number of uppercase characters allowed. */
	// @ApiMember(Description="Maximum number of uppercase characters allowed.")
	MaxUpper *int `json:"maxUpper,omitempty"`
	/** @description Minimum number of lowercase characters required. */
	// @ApiMember(Description="Minimum number of lowercase characters required.")
	MinLower *int `json:"minLower,omitempty"`
	/** @description Maximum number of lowercase characters allowed. */
	// @ApiMember(Description="Maximum number of lowercase characters allowed.")
	MaxLower *int `json:"maxLower,omitempty"`
	/** @description Minimum number of special characters required. */
	// @ApiMember(Description="Minimum number of special characters required.")
	MinSpecial *int `json:"minSpecial,omitempty"`
	/** @description Maximum number of special characters allowed. */
	// @ApiMember(Description="Maximum number of special characters allowed.")
	MaxSpecial *int `json:"maxSpecial,omitempty"`
	/** @description The set of characters counted as 'special', if restricted. */
	// @ApiMember(Description="The set of characters counted as 'special', if restricted.")
	AllowedSpecial *string `json:"allowedSpecial,omitempty"`
}

func (UpdatePasswordComplexity) CreateResponse() (r UpdatePasswordComplexityResponse) { return }
func (UpdatePasswordComplexity) HttpMethod() string                                   { return "PUT" }

/** @description Replaces the app return addresses a social sign-in may come back to. */
// @Route("/{version}/membership/authentication/app-return-urls", "PUT")
// @Api(Description="Replaces the app return addresses a social sign-in may come back to.")
type UpdateAppReturnUrls struct {
	CodeMashRequestBase
	/** @description The complete new list, e.g. ["myapp://auth/callback"]. Exact match; whatever is not in the list stops being allowed. */
	// @ApiMember(Description="The complete new list, e.g. [\"myapp://auth/callback\"]. Exact match; whatever is not in the list stops being allowed.")
	Urls []string `json:"urls"`
}

func (UpdateAppReturnUrls) CreateResponse() (r EmptyResponse) { return }
func (UpdateAppReturnUrls) HttpMethod() string                { return "PUT" }

/** @description Gets the project's configured membership authentication sign-in flows. */
// @Route("/{version}/membership/authentication", "GET")
// @Api(Description="Gets the project's configured membership authentication sign-in flows.")
type GetAuthenticationSettings struct {
	CodeMashRequestBase
}

func (GetAuthenticationSettings) CreateResponse() (r GetAuthenticationSettingsResponse) { return }
func (GetAuthenticationSettings) HttpMethod() string                                    { return "GET" }

/** @description Updates the project's membership authentication preferences. */
// @Route("/{version}/membership/authentication", "PUT")
// @Api(Description="Updates the project's membership authentication preferences.")
type UpdateAuthenticationSettings struct {
	CodeMashRequestBase
	/** @description Whether end users may sign in with a username in addition to email. */
	// @ApiMember(Description="Whether end users may sign in with a username in addition to email.")
	AllowUsernames bool `json:"allowUsernames,omitempty"`
}

func (UpdateAuthenticationSettings) CreateResponse() (r EmptyResponse) { return }
func (UpdateAuthenticationSettings) HttpMethod() string                { return "PUT" }

/** @description Delete database trigger */
// @Route("/{version}/database/schemas/triggers/{triggerId}", "DELETE")
// @Api(Description="Delete database trigger")
// @DataContract
type DeleteSchemaTrigger struct {
	DeleteTrigger
}

func (DeleteSchemaTrigger) CreateResponse() (r EmptyResponse) { return }
func (DeleteSchemaTrigger) HttpMethod() string                { return "DELETE" }

/** @description Disable database trigger */
// @Route("/{version}/database/schemas/triggers/{triggerId}/disable", "PATCH")
// @Api(Description="Disable database trigger")
// @DataContract
type DisableSchemaTrigger struct {
	DisableTrigger
}

func (DisableSchemaTrigger) CreateResponse() (r EmptyResponse) { return }
func (DisableSchemaTrigger) HttpMethod() string                { return "PATCH" }

/** @description Enable database trigger */
// @Route("/{version}/database/schemas/triggers/{triggerId}/enable", "PATCH")
// @Api(Description="Enable database trigger")
// @DataContract
type EnableSchemaTrigger struct {
	EnableTrigger
}

func (EnableSchemaTrigger) CreateResponse() (r EmptyResponse) { return }
func (EnableSchemaTrigger) HttpMethod() string                { return "PATCH" }

/** @description Gets database trigger by specified Id */
// @Route("/{version}/database/schemas/triggers/{id}", "GET")
// @Api(Description="Gets database trigger by specified Id")
type GetSchemaTrigger struct {
	GetTrigger
}

func (GetSchemaTrigger) CreateResponse() (r GetSchemaTriggerResponse) { return }
func (GetSchemaTrigger) HttpMethod() string                           { return "GET" }

/** @description Gets database triggers */
// @Route("/{version}/database/schemas/triggers", "GET")
// @Api(Description="Gets database triggers")
type GetSchemaTriggers struct {
	GetTriggers
}

func (GetSchemaTriggers) CreateResponse() (r GetSchemaTriggersResponse) { return }
func (GetSchemaTriggers) HttpMethod() string                            { return "GET" }

// @Route("/{version}/database/schemas/triggers", "POST")
// @DataContract
type SaveSchemaTrigger struct {
	SaveTrigger
}

func (SaveSchemaTrigger) CreateResponse() (r IdResponse) { return }
func (SaveSchemaTrigger) HttpMethod() string             { return "POST" }

/** @description Delete database taxonomy */
// @Route("/{version}/database/taxonomies/{Id}", "DELETE")
// @Api(Description="Delete database taxonomy")
type DeleteDatabaseTaxonomyRequest struct {
	CodeMashRequestBase
	/** @description Taxonomy id to delete, from get_database_taxonomies. */
	// @ApiMember(Description="Taxonomy id to delete, from get_database_taxonomies.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteDatabaseTaxonomyRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteDatabaseTaxonomyRequest) HttpMethod() string                { return "DELETE" }

/** @description Gets database taxonomy by id */
// @Route("/{version}/database/taxonomies/{id}", "GET")
// @Api(Description="Gets database taxonomy by id")
type GetDatabaseTaxonomy struct {
	CodeMashRequestBase
	/** @description Taxonomy id from get_database_taxonomies. */
	// @ApiMember(Description="Taxonomy id from get_database_taxonomies.", IsRequired=true)
	Id string `json:"id"`
}

func (GetDatabaseTaxonomy) CreateResponse() (r GetDatabaseTaxonomyResponse) { return }
func (GetDatabaseTaxonomy) HttpMethod() string                              { return "GET" }

/** @description Gets database taxonomies */
// @Route("/{version}/database/taxonomies", "GET")
// @Api(Description="Gets database taxonomies")
type GetDatabaseTaxonomies struct {
	CodeMashListPaginationRequestBase
	PagingArgs *PagingArgs `json:"pagingArgs,omitempty"`
}

func (GetDatabaseTaxonomies) CreateResponse() (r GetDatabaseTaxonomiesResponse) { return }
func (GetDatabaseTaxonomies) HttpMethod() string                                { return "GET" }

/** @description Returns the single-parent taxonomy structure tree */
// @Route("/{version}/database/taxonomies/tree", "GET")
// @Api(Description="Returns the single-parent taxonomy structure tree")
// @DataContract
type GetDatabaseTaxonomyTreeRequest struct {
	CodeMashRequestBase
	/** @description Set true to keep name / description as stored even when Accept-Language is sent (editors). The full translations are always in names / descriptions. */
	// @DataMember
	// @ApiMember(Description="Set true to keep name / description as stored even when Accept-Language is sent (editors). The full translations are always in names / descriptions.")
	AllLanguages bool `json:"allLanguages,omitempty"`
	/** @description When true, each taxonomy node also carries its own term tree (heavier response). */
	// @DataMember
	// @ApiMember(Description="When true, each taxonomy node also carries its own term tree (heavier response).")
	IncludeTerms bool `json:"includeTerms,omitempty"`
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetDatabaseTaxonomyTreeRequest) CreateResponse() (r GetDatabaseTaxonomyTreeResponse) { return }
func (GetDatabaseTaxonomyTreeRequest) HttpMethod() string                                  { return "GET" }

/** @description Creates or updates a database taxonomy */
// @Route("/{version}/database/taxonomies", "POST")
// @Api(Description="Creates or updates a database taxonomy")
// @DataContract
type SaveDatabaseTaxonomyRequest struct {
	CodeMashRequestBase
	/** @description Empty to create a new taxonomy; set to an existing taxonomy id (from get_database_taxonomies) to update it. An update replaces the whole taxonomy: send every field you want to keep (parentId, dependencies, description, schemas). */
	// @DataMember
	// @ApiMember(Description="Empty to create a new taxonomy; set to an existing taxonomy id (from get_database_taxonomies) to update it. An update replaces the whole taxonomy: send every field you want to keep (parentId, dependencies, description, schemas).")
	ViewId *string `json:"viewId,omitempty"`
	/** @description Human-entered taxonomy title (e.g. "Countries"); a slug is derived server-side. */
	// @DataMember
	// @ApiMember(Description="Human-entered taxonomy title (e.g. \"Countries\"); a slug is derived server-side.", IsRequired=true)
	TaxonomyName string `json:"taxonomyName"`
	/** @description Optional free-text description of the taxonomy. */
	// @DataMember
	// @ApiMember(Description="Optional free-text description of the taxonomy.")
	Description *string `json:"description,omitempty"`
	/** @description Optional raw JSON string (Norbix data meta-schema) describing custom meta fields for terms in this taxonomy. Omit to leave the taxonomy structural-only. */
	// @DataMember
	// @ApiMember(Description="Optional raw JSON string (Norbix data meta-schema) describing custom meta fields for terms in this taxonomy. Omit to leave the taxonomy structural-only.")
	TermsMetaDataSchema *string `json:"termsMetaDataSchema,omitempty"`
	/** @description Optional raw JSON string (Norbix UI/visual meta-schema) describing the term meta edit form. */
	// @DataMember
	// @ApiMember(Description="Optional raw JSON string (Norbix UI/visual meta-schema) describing the term meta edit form.")
	TermsMetaVisualSchema *string `json:"termsMetaVisualSchema,omitempty"`
	/** @description Optional parent taxonomy id. The child taxonomy points to its parent — e.g. set the Countries taxonomy's parentId to the Regions taxonomy id so each country term can be parented by a region term. Omit for a root taxonomy. */
	// @DataMember
	// @ApiMember(Description="Optional parent taxonomy id. The child taxonomy points to its parent — e.g. set the Countries taxonomy's parentId to the Regions taxonomy id so each country term can be parented by a region term. Omit for a root taxonomy.")
	ParentId *string `json:"parentId,omitempty"`
	/** @description Optional list of other taxonomy ids this taxonomy depends on for multi-parent terms. Omit for a self-contained taxonomy. */
	// @DataMember
	// @ApiMember(Description="Optional list of other taxonomy ids this taxonomy depends on for multi-parent terms. Omit for a self-contained taxonomy.")
	Dependencies []string `json:"dependencies,omitempty"`
}

func (SaveDatabaseTaxonomyRequest) CreateResponse() (r IdResponse) { return }
func (SaveDatabaseTaxonomyRequest) HttpMethod() string             { return "POST" }

/** @description Delete a single term from a taxonomy by id */
// @Route("/{version}/database/taxonomies/{TaxonomyId}/terms/{Id}", "DELETE")
// @Api(Description="Delete a single term from a taxonomy by id")
// @DataContract
type DeleteDatabaseTaxonomyTermRequest struct {
	CodeMashRequestBase
	/** @description Taxonomy id that owns the term, from get_database_taxonomies — or the taxonomy name (slug or title). */
	// @DataMember
	// @ApiMember(Description="Taxonomy id that owns the term, from get_database_taxonomies — or the taxonomy name (slug or title).", IsRequired=true)
	TaxonomyId string `json:"taxonomyId"`
	/** @description Term id to delete, from get_database_taxonomy_term_tree. */
	// @DataMember
	// @ApiMember(Description="Term id to delete, from get_database_taxonomy_term_tree.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (DeleteDatabaseTaxonomyTermRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteDatabaseTaxonomyTermRequest) HttpMethod() string                { return "DELETE" }

/** @description Delete many terms in a taxonomy matching the given filter */
// @Route("/{version}/database/taxonomies/{TaxonomyId}/terms/many", "DELETE")
// @Api(Description="Delete many terms in a taxonomy matching the given filter")
// @DataContract
type DeleteManyDatabaseTaxonomyTermsRequest struct {
	CodeMashRequestBase
	/** @description Taxonomy id whose terms to delete, from get_database_taxonomies — or the taxonomy name (slug or title). */
	// @DataMember
	// @ApiMember(Description="Taxonomy id whose terms to delete, from get_database_taxonomies — or the taxonomy name (slug or title).", IsRequired=true)
	TaxonomyId string `json:"taxonomyId"`
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description MongoDB extended-JSON match filter (a raw JSON object, e.g. {"active":false}) selecting which terms to delete. Automatically ANDed server-side with the taxonomyId, so it cannot affect other taxonomies. */
	// @DataMember
	// @ApiMember(Description="MongoDB extended-JSON match filter (a raw JSON object, e.g. {\"active\":false}) selecting which terms to delete. Automatically ANDed server-side with the taxonomyId, so it cannot affect other taxonomies.", IsRequired=true)
	Filter string `json:"filter"`
}

func (DeleteManyDatabaseTaxonomyTermsRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteManyDatabaseTaxonomyTermsRequest) HttpMethod() string                { return "DELETE" }

/** @description Get a single term from a taxonomy by id */
// @Route("/{version}/database/taxonomies/{TaxonomyId}/terms/{Id}", "GET")
// @Api(Description="Get a single term from a taxonomy by id")
// @DataContract
type GetDatabaseTaxonomyTermRequest struct {
	CodeMashRequestBase
	/** @description Set true to keep name / description as stored even when Accept-Language is sent (editors). The full translations are always in names / descriptions. */
	// @DataMember
	// @ApiMember(Description="Set true to keep name / description as stored even when Accept-Language is sent (editors). The full translations are always in names / descriptions.")
	AllLanguages bool `json:"allLanguages,omitempty"`
	/** @description Taxonomy id from get_database_taxonomies — or the taxonomy name (slug or title). */
	// @DataMember
	// @ApiMember(Description="Taxonomy id from get_database_taxonomies — or the taxonomy name (slug or title).", IsRequired=true)
	TaxonomyId string `json:"taxonomyId"`
	/** @description Term id from get_database_taxonomy_term_tree. */
	// @DataMember
	// @ApiMember(Description="Term id from get_database_taxonomy_term_tree.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetDatabaseTaxonomyTermRequest) CreateResponse() (r GetDatabaseTaxonomyTermResponse) { return }
func (GetDatabaseTaxonomyTermRequest) HttpMethod() string                                  { return "GET" }

/** @description Returns a merged term tree across a taxonomy and its child taxonomies */
// @Route("/{version}/database/taxonomies/{TaxonomyName}/merged-tree", "GET")
// @Api(Description="Returns a merged term tree across a taxonomy and its child taxonomies")
// @DataContract
type GetDatabaseMergedTermTreeRequest struct {
	CodeMashRequestBase
	/** @description Set true to keep name / description as stored even when Accept-Language is sent (editors). The full translations are always in names / descriptions. */
	// @DataMember
	// @ApiMember(Description="Set true to keep name / description as stored even when Accept-Language is sent (editors). The full translations are always in names / descriptions.")
	AllLanguages bool `json:"allLanguages,omitempty"`
	/** @description Root taxonomy slug/name or id, txn_… (from get_database_taxonomies). Its terms are the roots; child-taxonomy terms nest under them. */
	// @DataMember
	// @ApiMember(Description="Root taxonomy slug/name or id, txn_… (from get_database_taxonomies). Its terms are the roots; child-taxonomy terms nest under them.", IsRequired=true)
	TaxonomyName string `json:"taxonomyName"`
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetDatabaseMergedTermTreeRequest) CreateResponse() (r GetDatabaseMergedTermTreeResponse) {
	return
}
func (GetDatabaseMergedTermTreeRequest) HttpMethod() string { return "GET" }

/** @description Returns the whole term tree of a taxonomy (or a sub-tree) in one call */
// @Route("/{version}/database/taxonomies/{TaxonomyName}/terms/tree", "GET")
// @Api(Description="Returns the whole term tree of a taxonomy (or a sub-tree) in one call")
// @DataContract
type GetDatabaseTaxonomyTermTreeRequest struct {
	CodeMashRequestBase
	/** @description Set true to keep name / description as stored even when Accept-Language is sent (editors). The full translations are always in names / descriptions. */
	// @DataMember
	// @ApiMember(Description="Set true to keep name / description as stored even when Accept-Language is sent (editors). The full translations are always in names / descriptions.")
	AllLanguages bool `json:"allLanguages,omitempty"`
	/** @description Taxonomy slug/name (or its id, txn_…) to fetch the term tree for, from get_database_taxonomies. */
	// @DataMember
	// @ApiMember(Description="Taxonomy slug/name (or its id, txn_…) to fetch the term tree for, from get_database_taxonomies.", IsRequired=true)
	TaxonomyName string `json:"taxonomyName"`
	/** @description Optional term id to root the returned tree at a sub-tree instead of the whole taxonomy. */
	// @DataMember
	// @ApiMember(Description="Optional term id to root the returned tree at a sub-tree instead of the whole taxonomy.")
	RootTermId *string `json:"rootTermId,omitempty"`
	/** @description Optional maximum depth to return below the root. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="Optional maximum depth to return below the root.")
	Depth *int `json:"depth,omitempty"`
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetDatabaseTaxonomyTermTreeRequest) CreateResponse() (r GetDatabaseTaxonomyTermTreeResponse) {
	return
}
func (GetDatabaseTaxonomyTermTreeRequest) HttpMethod() string { return "GET" }

/** @description Insert a single term into a taxonomy */
// @Route("/{version}/database/taxonomies/{TaxonomyId}/terms", "POST")
// @Api(Description="Insert a single term into a taxonomy")
// @DataContract
type SaveDatabaseTaxonomyTermRequest struct {
	CodeMashRequestBase
	/** @description Taxonomy id to insert the term into, from get_database_taxonomies — or the taxonomy name (slug or title). */
	// @DataMember
	// @ApiMember(Description="Taxonomy id to insert the term into, from get_database_taxonomies — or the taxonomy name (slug or title).", IsRequired=true)
	TaxonomyId string `json:"taxonomyId"`
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The term to insert, as a MongoDB extended-JSON document string (a raw JSON object). Supported term fields: name (string, or a {lang:value} map — required); description; slug (optional — the URL-safe name, unique inside the taxonomy; derived from name when omitted, e.g. 'France' → 'france', with a -2, -3… suffix when another term of the taxonomy already has that derived slug; an explicit slug another term has is refused, CM-ERRORS-TAXONOMIES-012); order (integer sort position, lower shows first — omit for unordered); parentId (id of the single parent term); multiParents ("additional categories": array of {taxonomyId, parentId}). The server stamps taxonomyId/taxonomyName automatically — do not include them. Example: {"name":"France","order":1}. */
	// @DataMember
	// @ApiMember(Description="The term to insert, as a MongoDB extended-JSON document string (a raw JSON object). Supported term fields: name (string, or a {lang:value} map — required); description; slug (optional — the URL-safe name, unique inside the taxonomy; derived from name when omitted, e.g. 'France' → 'france', with a -2, -3… suffix when another term of the taxonomy already has that derived slug; an explicit slug another term has is refused, CM-ERRORS-TAXONOMIES-012); order (integer sort position, lower shows first — omit for unordered); parentId (id of the single parent term); multiParents (\"additional categories\": array of {taxonomyId, parentId}). The server stamps taxonomyId/taxonomyName automatically — do not include them. Example: {\"name\":\"France\",\"order\":1}.", IsRequired=true)
	Document string `json:"document"`
}

func (SaveDatabaseTaxonomyTermRequest) CreateResponse() (r IdResponse) { return }
func (SaveDatabaseTaxonomyTermRequest) HttpMethod() string             { return "POST" }

/** @description Update a single term in a taxonomy by id */
// @Route("/{version}/database/taxonomies/{TaxonomyId}/terms/{Id}", "PUT")
// @Api(Description="Update a single term in a taxonomy by id")
// @DataContract
type UpdateDatabaseTaxonomyTermRequest struct {
	CodeMashRequestBase
	/** @description Taxonomy id that owns the term, from get_database_taxonomies — or the taxonomy name (slug or title). */
	// @DataMember
	// @ApiMember(Description="Taxonomy id that owns the term, from get_database_taxonomies — or the taxonomy name (slug or title).", IsRequired=true)
	TaxonomyId string `json:"taxonomyId"`
	/** @description Term id to update, from get_database_taxonomy_term_tree. */
	// @DataMember
	// @ApiMember(Description="Term id to update, from get_database_taxonomy_term_tree.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Partial update document as MongoDB extended-JSON (a raw JSON object of fields to change), applied with $set — only the given fields change. Updatable term fields: name (string or {lang:value} map — a new name re-derives the slug unless 'slug' is sent too; a derived slug another term has gets a -2, -3… suffix); slug (optional — set explicitly, unique inside the taxonomy, CM-ERRORS-TAXONOMIES-012 when another term has it); description; order (integer sort position, lower shows first — use this to numerate/rank terms; set null to clear); parentId (single parent term id — a term from THIS taxonomy's parent taxonomy; e.g. link a country to its region by setting the country term's parentId to the region term id); multiParents ("additional categories": array of {taxonomyId, parentId}). Example to rank a term: {"order":1}. */
	// @DataMember
	// @ApiMember(Description="Partial update document as MongoDB extended-JSON (a raw JSON object of fields to change), applied with $set — only the given fields change. Updatable term fields: name (string or {lang:value} map — a new name re-derives the slug unless 'slug' is sent too; a derived slug another term has gets a -2, -3… suffix); slug (optional — set explicitly, unique inside the taxonomy, CM-ERRORS-TAXONOMIES-012 when another term has it); description; order (integer sort position, lower shows first — use this to numerate/rank terms; set null to clear); parentId (single parent term id — a term from THIS taxonomy's parent taxonomy; e.g. link a country to its region by setting the country term's parentId to the region term id); multiParents (\"additional categories\": array of {taxonomyId, parentId}). Example to rank a term: {\"order\":1}.", IsRequired=true)
	Update string `json:"update"`
}

func (UpdateDatabaseTaxonomyTermRequest) CreateResponse() (r EmptyResponse) { return }
func (UpdateDatabaseTaxonomyTermRequest) HttpMethod() string                { return "PUT" }

/** @description Creates every collection and taxonomy of a compiled IF bundle, linked and published */
// @Route("/{version}/database/schemas/apply-bundle", "POST")
// @Api(Description="Creates every collection and taxonomy of a compiled IF bundle, linked and published")
// @DataContract
type ApplyDatabaseSchemaBundleRequest struct {
	CodeMashRequestBase
	/** @description Comma-separated catalog entity ids to create from the reviewed catalog (e.g. "blog_posts,comments"). The usual input. */
	// @DataMember
	// @ApiMember(Description="Comma-separated catalog entity ids to create from the reviewed catalog (e.g. \"blog_posts,comments\"). The usual input.")
	Entities *string `json:"entities,omitempty"`
	/** @description Only for entities the catalog lacks: one IF entity object or an array of IF objects (JSON string). May also hold catalog refs with add_fields / remove_fields. */
	// @DataMember
	// @ApiMember(Description="Only for entities the catalog lacks: one IF entity object or an array of IF objects (JSON string). May also hold catalog refs with add_fields / remove_fields.")
	BundleJson *string `json:"bundleJson,omitempty"`
	/** @description Field tier to compile: minimal | standard (default) | extended. */
	// @DataMember
	// @ApiMember(Description="Field tier to compile: minimal | standard (default) | extended.")
	Tier *string `json:"tier,omitempty"`
	/** @description true = mark free-text fields (title, body, excerpt …) translatable for multilingual content. Default false. */
	// @DataMember
	// @ApiMember(Description="true = mark free-text fields (title, body, excerpt …) translatable for multilingual content. Default false.")
	Translatable bool `json:"translatable,omitempty"`
	/** @description false = leave every collection as a draft instead of publishing v1. Empty = true (publish v1). */
	// @DataMember
	// @ApiMember(Description="false = leave every collection as a draft instead of publishing v1. Empty = true (publish v1).")
	Publish *bool `json:"publish,omitempty"`
}

func (ApplyDatabaseSchemaBundleRequest) CreateResponse() (r ApplyDatabaseSchemaBundleResponse) {
	return
}
func (ApplyDatabaseSchemaBundleRequest) HttpMethod() string { return "POST" }

/** @description Delete database schema (collection) */
// @Route("/{version}/database/schemas/{Id}", "DELETE")
// @Api(Description="Delete database schema (collection)")
type DeleteDatabaseSchemaRequest struct {
	CodeMashRequestBase
	/** @description Schema id to delete, from get_database_schemas. */
	// @ApiMember(Description="Schema id to delete, from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteDatabaseSchemaRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteDatabaseSchemaRequest) HttpMethod() string                { return "DELETE" }

/** @description Discards the working-copy draft of a database schema without publishing */
// @Route("/{version}/database/schemas/{Id}/draft", "DELETE")
// @Api(Description="Discards the working-copy draft of a database schema without publishing")
// @DataContract
type DiscardDatabaseSchemaDraftRequest struct {
	CodeMashRequestBase
	/** @description Schema id whose draft to discard, from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id whose draft to discard, from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
}

func (DiscardDatabaseSchemaDraftRequest) CreateResponse() (r EmptyResponse) { return }
func (DiscardDatabaseSchemaDraftRequest) HttpMethod() string                { return "DELETE" }

/** @description List the endUserOwnRecords switch of every schema (and turn it on for named schemas) */
// @Route("/{version}/database/schemas/end-user-own-records", "POST")
// @Api(Description="List the endUserOwnRecords switch of every schema (and turn it on for named schemas)")
type EndUserOwnRecordsReportRequest struct {
	CodeMashRequestBase
	/** @description True = only list. False = turn the switch on for the schemas in 'enable'. Empty = true (only list). */
	// @ApiMember(Description="True = only list. False = turn the switch on for the schemas in 'enable'. Empty = true (only list).")
	DryRun *bool `json:"dryRun,omitempty"`
	/** @description Schema names to turn the switch ON for (only with dryRun:false). Empty = change nothing. */
	// @ApiMember(Description="Schema names to turn the switch ON for (only with dryRun:false). Empty = change nothing.")
	Enable []string `json:"enable"`
}

func (EndUserOwnRecordsReportRequest) CreateResponse() (r EndUserOwnRecordsReportResponse) { return }
func (EndUserOwnRecordsReportRequest) HttpMethod() string                                  { return "POST" }

/** @description Gets database schema by id */
// @Route("/{version}/database/schemas/{id}", "GET")
// @Api(Description="Gets database schema by id")
// @DataContract
type GetDatabaseSchema struct {
	CodeMashRequestBase
	/** @description Schema id from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional published version number to pin; omit for the latest published version. */
	// @DataMember(Name="version")
	// @ApiMember(DataType="integer", Description="Optional published version number to pin; omit for the latest published version.", Name="version", ParameterType="query")
	Version *int `json:"version,omitempty"`
}

func (GetDatabaseSchema) CreateResponse() (r GetDatabaseSchemaResponse) { return }
func (GetDatabaseSchema) HttpMethod() string                            { return "GET" }

/** @description Gets database schemas (collections) */
// @Route("/{version}/database/schemas", "GET")
// @Api(Description="Gets database schemas (collections)")
type GetDatabaseSchemas struct {
	CodeMashListPaginationRequestBase
	PagingArgs *PagingArgs `json:"pagingArgs,omitempty"`
}

func (GetDatabaseSchemas) CreateResponse() (r GetDatabaseSchemasResponse) { return }
func (GetDatabaseSchemas) HttpMethod() string                             { return "GET" }

/** @description Gets the current draft of a database schema */
// @Route("/{version}/database/schemas/{Id}/draft", "GET")
// @Api(Description="Gets the current draft of a database schema")
// @DataContract
type GetDatabaseSchemaDraft struct {
	CodeMashRequestBase
	/** @description Schema id from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
}

func (GetDatabaseSchemaDraft) CreateResponse() (r GetDatabaseSchemaDraftResponse) { return }
func (GetDatabaseSchemaDraft) HttpMethod() string                                 { return "GET" }

/** @description Gets the Norbix index status of a database schema */
// @Route("/{version}/database/schemas/{Id}/index-status", "GET")
// @Api(Description="Gets the Norbix index status of a database schema")
// @DataContract
type GetDatabaseSchemaIndexStatus struct {
	CodeMashRequestBase
	/** @description Schema id from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
}

func (GetDatabaseSchemaIndexStatus) CreateResponse() (r GetDatabaseSchemaIndexStatusResponse) { return }
func (GetDatabaseSchemaIndexStatus) HttpMethod() string                                       { return "GET" }

/** @description Gets database schema records-list display settings */
// @Route("/{version}/database/schemas/{Id}/list-settings", "GET")
// @Api(Description="Gets database schema records-list display settings")
// @DataContract
type GetDatabaseSchemaListSettings struct {
	CodeMashRequestBase
	/** @description Schema id from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
}

func (GetDatabaseSchemaListSettings) CreateResponse() (r GetDatabaseSchemaListSettingsResponse) {
	return
}
func (GetDatabaseSchemaListSettings) HttpMethod() string { return "GET" }

/** @description Structural diff between two published versions of a database schema */
// @Route("/{version}/database/schemas/{Id}/versions/diff", "GET")
// @Api(Description="Structural diff between two published versions of a database schema")
// @DataContract
type GetDatabaseSchemaVersionDiff struct {
	CodeMashRequestBase
	/** @description Schema id from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
	/** @description Earlier published version number to diff from. Get valid values from get_database_schema_versions. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="Earlier published version number to diff from. Get valid values from get_database_schema_versions.", IsRequired=true)
	FromVersion int `json:"fromVersion"`
	/** @description Later published version number to diff to. Get valid values from get_database_schema_versions. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="Later published version number to diff to. Get valid values from get_database_schema_versions.", IsRequired=true)
	ToVersion int `json:"toVersion"`
}

func (GetDatabaseSchemaVersionDiff) CreateResponse() (r GetDatabaseSchemaVersionDiffResponse) { return }
func (GetDatabaseSchemaVersionDiff) HttpMethod() string                                       { return "GET" }

/** @description Lists published version summaries for a database schema */
// @Route("/{version}/database/schemas/{Id}/versions", "GET")
// @Api(Description="Lists published version summaries for a database schema")
// @DataContract
type GetDatabaseSchemaVersions struct {
	CodeMashRequestBase
	/** @description Schema id from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
}

func (GetDatabaseSchemaVersions) CreateResponse() (r GetDatabaseSchemaVersionsResponse) { return }
func (GetDatabaseSchemaVersions) HttpMethod() string                                    { return "GET" }

// @Route("/{version}/database/schemas/{Id}/publish", "POST")
// @DataContract
type PublishDatabaseSchemaRequest struct {
	CodeMashRequestBase
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	Confirmed bool `json:"confirmed,omitempty"`
}

func (PublishDatabaseSchemaRequest) CreateResponse() (r EmptyResponse) { return }
func (PublishDatabaseSchemaRequest) HttpMethod() string                { return "POST" }

/** @description Renames a database schema (collection) */
// @Route("/{version}/database/schemas/{Id}/rename", "PUT")
// @Api(Description="Renames a database schema (collection)")
// @DataContract
type RenameDatabaseSchemaRequest struct {
	CodeMashRequestBase
	/** @description Schema id to rename, from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id to rename, from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
	/** @description New human-entered title (e.g. "Company Employees"); the slug is derived server-side. */
	// @DataMember
	// @ApiMember(Description="New human-entered title (e.g. \"Company Employees\"); the slug is derived server-side.", IsRequired=true)
	Title string `json:"title"`
}

func (RenameDatabaseSchemaRequest) CreateResponse() (r EmptyResponse) { return }
func (RenameDatabaseSchemaRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/database/schemas", "POST")
// @DataContract
type SaveDatabaseSchemaRequest struct {
	CodeMashRequestBase
	/** @description Empty to create a new schema; set to an existing schema id (from get_database_schemas) to update its draft. */
	// @DataMember
	// @ApiMember(Description="Empty to create a new schema; set to an existing schema id (from get_database_schemas) to update its draft.")
	ViewId *string `json:"viewId,omitempty"`
	/** @description Human-entered schema title (e.g. "Company Employees"); a slug is derived server-side. */
	// @DataMember
	// @ApiMember(Description="Human-entered schema title (e.g. \"Company Employees\"); a slug is derived server-side.", IsRequired=true)
	SchemaName string `json:"schemaName"`
	/** @description Raw JSON string matching the Norbix data meta-schema (https://norbix.ai/schemas/meta/v1.json). When unsure of the shape, read an existing schema with get_database_schema first. */
	// @DataMember
	// @ApiMember(Description="Raw JSON string matching the Norbix data meta-schema (https://norbix.ai/schemas/meta/v1.json). When unsure of the shape, read an existing schema with get_database_schema first.")
	DataSchema *string `json:"dataSchema,omitempty"`
	/** @description OPTIONAL raw JSON string matching the Norbix UI/visual meta-schema (https://norbix.ai/schemas/ui/v1.json), describing the record form layout. If omitted or invalid, the backend auto-generates a flat-list form from the data schema; provide it to control the layout. */
	// @DataMember
	// @ApiMember(Description="OPTIONAL raw JSON string matching the Norbix UI/visual meta-schema (https://norbix.ai/schemas/ui/v1.json), describing the record form layout. If omitted or invalid, the backend auto-generates a flat-list form from the data schema; provide it to control the layout.")
	VisualSchema *string `json:"visualSchema,omitempty"`
	/** @description Optional schema-level settings (e.g. record validation behavior). */
	// @DataMember
	// @ApiMember(Description="Optional schema-level settings (e.g. record validation behavior).")
	Settings *SchemaSettingsDto `json:"settings,omitempty"`
}

func (SaveDatabaseSchemaRequest) CreateResponse() (r IdResponse) { return }
func (SaveDatabaseSchemaRequest) HttpMethod() string             { return "POST" }

/** @description Saves the working-copy draft of a database schema */
// @Route("/{version}/database/schemas/{Id}/draft", "PUT")
// @Api(Description="Saves the working-copy draft of a database schema")
// @DataContract
type UpdateDatabaseSchemaDraftRequest struct {
	CodeMashRequestBase
	/** @description Schema id whose draft to replace, from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id whose draft to replace, from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
	/** @description Raw JSON string matching the Norbix data meta-schema (https://norbix.ai/schemas/meta/v1.json) for the draft's data schema. */
	// @DataMember
	// @ApiMember(Description="Raw JSON string matching the Norbix data meta-schema (https://norbix.ai/schemas/meta/v1.json) for the draft's data schema.")
	DataSchema *string `json:"dataSchema,omitempty"`
	/** @description OPTIONAL raw JSON string matching the Norbix UI/visual meta-schema (https://norbix.ai/schemas/ui/v1.json) for the draft's record form. If omitted or empty (no field cell), the backend auto-generates a flat-list form from the data schema; a layout that fails the meta-schema is refused with the key named. */
	// @DataMember
	// @ApiMember(Description="OPTIONAL raw JSON string matching the Norbix UI/visual meta-schema (https://norbix.ai/schemas/ui/v1.json) for the draft's record form. If omitted or empty (no field cell), the backend auto-generates a flat-list form from the data schema; a layout that fails the meta-schema is refused with the key named.")
	VisualSchema *string `json:"visualSchema,omitempty"`
}

func (UpdateDatabaseSchemaDraftRequest) CreateResponse() (r EmptyResponse) { return }
func (UpdateDatabaseSchemaDraftRequest) HttpMethod() string                { return "PUT" }

/** @description Saves a database schema's embed setting: which records go into the project's AI knowledge */
// @Route("/{version}/database/schemas/{Id}/embed", "PUT")
// @Api(Description="Saves a database schema's embed setting: which records go into the project's AI knowledge")
// @DataContract
type UpdateDatabaseSchemaEmbedRequest struct {
	CodeMashRequestBase
	/** @description Schema id whose embed setting to save, from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id whose embed setting to save, from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
	/** @description The complete embed setting (full replace): enabled, fields, embeddingIntegrationId (empty = the project's default), perUser. */
	// @DataMember
	// @ApiMember(Description="The complete embed setting (full replace): enabled, fields, embeddingIntegrationId (empty = the project's default), perUser.", IsRequired=true)
	Embed SchemaEmbedSettingsDto `json:"embed"`
}

func (UpdateDatabaseSchemaEmbedRequest) CreateResponse() (r EmptyResponse) { return }
func (UpdateDatabaseSchemaEmbedRequest) HttpMethod() string                { return "PUT" }

/** @description Updates database schema records-list display settings */
// @Route("/{version}/database/schemas/{Id}/list-settings", "PUT")
// @Api(Description="Updates database schema records-list display settings")
// @DataContract
type UpdateDatabaseSchemaListSettingsRequest struct {
	CodeMashRequestBase
	/** @description Schema id whose list settings to update, from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id whose list settings to update, from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
	/** @description The complete new list settings object (full replace). */
	// @DataMember
	// @ApiMember(Description="The complete new list settings object (full replace).", IsRequired=true)
	Settings SchemaListSettingsDto `json:"settings"`
}

func (UpdateDatabaseSchemaListSettingsRequest) CreateResponse() (r EmptyResponse) { return }
func (UpdateDatabaseSchemaListSettingsRequest) HttpMethod() string                { return "PUT" }

/** @description Updates database schema settings */
// @Route("/{version}/database/schemas/{Id}/settings", "PUT")
// @Api(Description="Updates database schema settings")
// @DataContract
type UpdateDatabaseSchemaSettingsRequest struct {
	CodeMashRequestBase
	/** @description Schema id whose settings to update, from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id whose settings to update, from get_database_schemas.", IsRequired=true)
	Id string `json:"id"`
	/** @description The new schema settings object. */
	// @DataMember
	// @ApiMember(Description="The new schema settings object.", IsRequired=true)
	Settings SchemaSettingsDto `json:"settings"`
}

func (UpdateDatabaseSchemaSettingsRequest) CreateResponse() (r EmptyResponse) { return }
func (UpdateDatabaseSchemaSettingsRequest) HttpMethod() string                { return "PUT" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/aggregate", "POST")
// @Api(Description="Database")
type AggregateRecords struct {
	CodeMashRequestBase
	/** @description The collection (schema) name to run the aggregation against. */
	// @ApiMember(Description="The collection (schema) name to run the aggregation against.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The aggregation pipeline as a MongoDB extended-JSON array of stages. */
	// @ApiMember(Description="The aggregation pipeline as a MongoDB extended-JSON array of stages.", IsRequired=true)
	Pipeline string `json:"pipeline"`
}

func (AggregateRecords) CreateResponse() (r AggregateRecordsResponse) { return }
func (AggregateRecords) HttpMethod() string                           { return "POST" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/{id}/responsibility", "PUT")
// @Api(Description="Database")
type ChangeRecordResponsibility struct {
	CodeMashRequestBase
	/** @description The collection (schema) name the record lives in. */
	// @ApiMember(Description="The collection (schema) name the record lives in.", IsRequired=true)
	CollectionName string `json:"collectionName"`
	/** @description The id of the record whose responsibility changes. */
	// @ApiMember(Description="The id of the record whose responsibility changes.", IsRequired=true)
	Id                    string  `json:"id"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The new responsible user (owner) id. */
	// @ApiMember(Description="The new responsible user (owner) id.", IsRequired=true)
	NewResponsibleUserId string `json:"newResponsibleUserId"`
}

func (ChangeRecordResponsibility) CreateResponse() (r EmptyResponse) { return }
func (ChangeRecordResponsibility) HttpMethod() string                { return "PUT" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/count", "GET")
// @Api(Description="Database")
type CountRecords struct {
	CodeMashRequestBase
	/** @description The collection (schema) name to count records in. */
	// @ApiMember(Description="The collection (schema) name to count records in.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional MongoDB extended-JSON filter. Empty means count all records. */
	// @ApiMember(Description="Optional MongoDB extended-JSON filter. Empty means count all records.")
	Filter        *string `json:"filter,omitempty"`
	SchemaVersion *int    `json:"schemaVersion,omitempty"`
}

func (CountRecords) CreateResponse() (r CountRecordsResponse) { return }
func (CountRecords) HttpMethod() string                       { return "GET" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/many", "DELETE")
// @Api(Description="Database")
type DeleteManyRecords struct {
	CodeMashRequestBase
	/** @description The collection (schema) name the records live in. */
	// @ApiMember(Description="The collection (schema) name the records live in.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The match filter as a MongoDB extended-JSON document. Required. An empty object ({}) matches every record and is refused unless AllRecords is true. */
	// @ApiMember(Description="The match filter as a MongoDB extended-JSON document. Required. An empty object ({}) matches every record and is refused unless AllRecords is true.", IsRequired=true)
	Filter string `json:"filter"`
	/** @description Set to true to delete EVERY record of the collection with an empty filter ({}). Without it an empty filter is refused (CM-ERRORS-DATABASE-037). */
	// @ApiMember(Description="Set to true to delete EVERY record of the collection with an empty filter ({}). Without it an empty filter is refused (CM-ERRORS-DATABASE-037).")
	AllRecords *bool `json:"allRecords,omitempty"`
}

func (DeleteManyRecords) CreateResponse() (r EmptyResponse) { return }
func (DeleteManyRecords) HttpMethod() string                { return "DELETE" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/{id}", "DELETE")
// @Api(Description="Database")
type DeleteRecord struct {
	CodeMashRequestBase
	/** @description The collection (schema) name the record lives in. */
	// @ApiMember(Description="The collection (schema) name the record lives in.", IsRequired=true)
	CollectionName string `json:"collectionName"`
	/** @description The id of the record to delete. */
	// @ApiMember(Description="The id of the record to delete.", IsRequired=true)
	Id                    string  `json:"id"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (DeleteRecord) CreateResponse() (r EmptyResponse) { return }
func (DeleteRecord) HttpMethod() string                { return "DELETE" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/distinct", "GET")
// @Api(Description="Database")
type DistinctRecordValues struct {
	CodeMashRequestBase
	/** @description The collection (schema) name to read from. */
	// @ApiMember(Description="The collection (schema) name to read from.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The document field (dotted path allowed) to get distinct values for, e.g. 'status'. */
	// @ApiMember(Description="The document field (dotted path allowed) to get distinct values for, e.g. 'status'.", IsRequired=true)
	Field string `json:"field"`
	/** @description Optional MongoDB extended-JSON filter. Empty means consider all records. */
	// @ApiMember(Description="Optional MongoDB extended-JSON filter. Empty means consider all records.")
	Filter        *string `json:"filter,omitempty"`
	SchemaVersion *int    `json:"schemaVersion,omitempty"`
}

func (DistinctRecordValues) CreateResponse() (r DistinctRecordValuesResponse) { return }
func (DistinctRecordValues) HttpMethod() string                               { return "GET" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/aggregates/{aggregateId}/execute", "POST")
// @Api(Description="Database")
type ExecuteRecordsAggregate struct {
	CodeMashRequestBase
	/** @description The collection (schema) name to run the saved aggregation against. */
	// @ApiMember(Description="The collection (schema) name to run the saved aggregation against.", IsRequired=true)
	CollectionName string `json:"collectionName"`
	/** @description The saved aggregate id (maggr_…) to execute. */
	// @ApiMember(Description="The saved aggregate id (maggr_…) to execute.", IsRequired=true)
	AggregateId           string  `json:"aggregateId"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional key/value substitutions for {TokenKey} placeholders in the saved pipeline. */
	// @ApiMember(Description="Optional key/value substitutions for {TokenKey} placeholders in the saved pipeline.")
	Tokens map[string]string `json:"tokens,omitempty"`
}

func (ExecuteRecordsAggregate) CreateResponse() (r ExecuteRecordsAggregateResponse) { return }
func (ExecuteRecordsAggregate) HttpMethod() string                                  { return "POST" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}", "GET")
// @Api(Description="Database")
type FindRecords struct {
	CodeMashListPaginationRequestBase
	/** @description The collection (schema) name to read from. */
	// @ApiMember(Description="The collection (schema) name to read from.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional MongoDB extended-JSON filter. Empty means match all records. */
	// @ApiMember(Description="Optional MongoDB extended-JSON filter. Empty means match all records.")
	Filter *string `json:"filter,omitempty"`
	/** @description Optional contact id (ct_…) — only that contact's records are returned. */
	// @ApiMember(Description="Optional contact id (ct_…) — only that contact's records are returned.")
	ContactId     *string     `json:"contactId,omitempty"`
	SchemaVersion *int        `json:"schemaVersion,omitempty"`
	PagingArgs    *PagingArgs `json:"pagingArgs,omitempty"`
	SortBy        *string     `json:"sortBy,omitempty"`
	SortOrder     *int        `json:"sortOrder,omitempty"`
	/** @description Set true to get every reference value as { id, display } (display = the target's displayField per the schema; null when the target is gone). Needs read permission on every source the schema links to (users, roles, taxonomy, collection, files) — otherwise the read is refused with CM-ERRORS-DATABASE-056 naming the source. Default false returns the stored ids. */
	// @ApiMember(Description="Set true to get every reference value as { id, display } (display = the target's displayField per the schema; null when the target is gone). Needs read permission on every source the schema links to (users, roles, taxonomy, collection, files) — otherwise the read is refused with CM-ERRORS-DATABASE-056 naming the source. Default false returns the stored ids.")
	ExpandReferences bool `json:"expandReferences,omitempty"`
	AllLanguages     bool `json:"allLanguages,omitempty"`
}

func (FindRecords) CreateResponse() (r FindRecordsResponse) { return }
func (FindRecords) HttpMethod() string                      { return "GET" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/{id}", "GET")
// @Api(Description="Database")
type FindOneRecord struct {
	CodeMashRequestBase
	/** @description The collection (schema) name to read from. */
	// @ApiMember(Description="The collection (schema) name to read from.", IsRequired=true)
	CollectionName string `json:"collectionName"`
	/** @description The id of the record to fetch. */
	// @ApiMember(Description="The id of the record to fetch.", IsRequired=true)
	Id                    string  `json:"id"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Set true to get every reference value as { id, display } (display = the target's displayField per the schema; null when the target is gone). Needs read permission on every source the schema links to (users, roles, taxonomy, collection, files) — otherwise the read is refused with CM-ERRORS-DATABASE-056 naming the source. Default false returns the stored ids. */
	// @ApiMember(Description="Set true to get every reference value as { id, display } (display = the target's displayField per the schema; null when the target is gone). Needs read permission on every source the schema links to (users, roles, taxonomy, collection, files) — otherwise the read is refused with CM-ERRORS-DATABASE-056 naming the source. Default false returns the stored ids.")
	ExpandReferences bool `json:"expandReferences,omitempty"`
	AllLanguages     bool `json:"allLanguages,omitempty"`
}

func (FindOneRecord) CreateResponse() (r FindOneRecordResponse) { return }
func (FindOneRecord) HttpMethod() string                        { return "GET" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/indexes", "GET")
// @Api(Description="Database")
// @DataContract
type GetCollectionIndexes struct {
	CodeMashRequestBase
	/** @description The collection (schema) name to inspect. */
	// @DataMember
	// @ApiMember(Description="The collection (schema) name to inspect.", IsRequired=true)
	CollectionName string `json:"collectionName"`
	// @DataMember
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetCollectionIndexes) CreateResponse() (r GetCollectionIndexesResponse) { return }
func (GetCollectionIndexes) HttpMethod() string                               { return "GET" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/many", "POST")
// @Api(Description="Database")
type InsertManyRecords struct {
	CodeMashRequestBase
	/** @description The collection (schema) name to insert into. */
	// @ApiMember(Description="The collection (schema) name to insert into.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The records to insert as a MongoDB extended-JSON array of documents. A sent _id that belongs to a soft-deleted record of the collection is refused with CM-ERRORS-DATABASE-071 (409): use a new id or leave _id out. */
	// @ApiMember(Description="The records to insert as a MongoDB extended-JSON array of documents. A sent _id that belongs to a soft-deleted record of the collection is refused with CM-ERRORS-DATABASE-071 (409): use a new id or leave _id out.", IsRequired=true)
	Documents string `json:"documents"`
}

func (InsertManyRecords) CreateResponse() (r EmptyResponse) { return }
func (InsertManyRecords) HttpMethod() string                { return "POST" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}", "POST")
// @Api(Description="Database")
type InsertRecord struct {
	CodeMashRequestBase
	/** @description The collection (schema) name to insert into. */
	// @ApiMember(Description="The collection (schema) name to insert into.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The record to insert, as a MongoDB extended-JSON document string. A sent _id that belongs to a soft-deleted record of the collection is refused with CM-ERRORS-DATABASE-071 (409): use a new id or leave _id out. */
	// @ApiMember(Description="The record to insert, as a MongoDB extended-JSON document string. A sent _id that belongs to a soft-deleted record of the collection is refused with CM-ERRORS-DATABASE-071 (409): use a new id or leave _id out.", IsRequired=true)
	Document string `json:"document"`
}

func (InsertRecord) CreateResponse() (r IdResponse) { return }
func (InsertRecord) HttpMethod() string             { return "POST" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/{id}/replace", "PUT")
// @Api(Description="Database")
type ReplaceRecord struct {
	CodeMashRequestBase
	/** @description The collection (schema) name the record lives in. */
	// @ApiMember(Description="The collection (schema) name the record lives in.", IsRequired=true)
	CollectionName string `json:"collectionName"`
	/** @description The id of the record to replace. */
	// @ApiMember(Description="The id of the record to replace.", IsRequired=true)
	Id                    string  `json:"id"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The replacement document as MongoDB extended-JSON. */
	// @ApiMember(Description="The replacement document as MongoDB extended-JSON.", IsRequired=true)
	Replacement string `json:"replacement"`
}

func (ReplaceRecord) CreateResponse() (r EmptyResponse) { return }
func (ReplaceRecord) HttpMethod() string                { return "PUT" }

/** @description Database */
// @Route("/{version}/database/collections/seed", "POST")
// @Api(Description="Database")
type SeedCollectionRecords struct {
	CodeMashRequestBase
	/** @description Seeding mode: 'dummy' (server-generated sample data, default) or 'realistic' (caller-supplied documents). */
	// @ApiMember(Description="Seeding mode: 'dummy' (server-generated sample data, default) or 'realistic' (caller-supplied documents).")
	Mode                  *string `json:"mode,omitempty"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description JSON array of {collectionName, count?, documents?}. count applies to dummy mode (max 100 per collection); documents (extended-JSON objects, may contain $seedRef placeholders) apply to realistic mode. */
	// @ApiMember(Description="JSON array of {collectionName, count?, documents?}. count applies to dummy mode (max 100 per collection); documents (extended-JSON objects, may contain $seedRef placeholders) apply to realistic mode.", IsRequired=true)
	Collections string `json:"collections"`
}

func (SeedCollectionRecords) CreateResponse() (r SeedCollectionRecordsResponse) { return }
func (SeedCollectionRecords) HttpMethod() string                                { return "POST" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/many", "PUT")
// @Api(Description="Database")
type UpdateManyRecords struct {
	CodeMashRequestBase
	/** @description The collection (schema) name the records live in. */
	// @ApiMember(Description="The collection (schema) name the records live in.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The match filter as a MongoDB extended-JSON document. An empty object ({}) matches every record and is refused unless AllRecords is true. */
	// @ApiMember(Description="The match filter as a MongoDB extended-JSON document. An empty object ({}) matches every record and is refused unless AllRecords is true.", IsRequired=true)
	Filter string `json:"filter"`
	/** @description Set to true to update EVERY record of the collection with an empty filter ({}). Without it an empty filter is refused (CM-ERRORS-DATABASE-037). */
	// @ApiMember(Description="Set to true to update EVERY record of the collection with an empty filter ({}). Without it an empty filter is refused (CM-ERRORS-DATABASE-037).")
	AllRecords *bool `json:"allRecords,omitempty"`
	/** @description The partial update document (applied with $set), as MongoDB extended-JSON. Dotted paths reach nested data: {"address.city":"Vilnius"}, {"lines.$[].qty":1}, or {"lines.$[line].qty":3} together with ArrayFilters. */
	// @ApiMember(Description="The partial update document (applied with $set), as MongoDB extended-JSON. Dotted paths reach nested data: {\"address.city\":\"Vilnius\"}, {\"lines.$[].qty\":1}, or {\"lines.$[line].qty\":3} together with ArrayFilters.", IsRequired=true)
	Update string `json:"update"`
	/** @description Optional MongoDB arrayFilters — a JSON array of filter documents, one per $[name] identifier used in the Update paths, e.g. [{"line.sku":"A-1"}] for {"lines.$[line].qty":3}. */
	// @ApiMember(Description="Optional MongoDB arrayFilters — a JSON array of filter documents, one per $[name] identifier used in the Update paths, e.g. [{\"line.sku\":\"A-1\"}] for {\"lines.$[line].qty\":3}.")
	ArrayFilters *string `json:"arrayFilters,omitempty"`
}

func (UpdateManyRecords) CreateResponse() (r EmptyResponse) { return }
func (UpdateManyRecords) HttpMethod() string                { return "PUT" }

/** @description Database */
// @Route("/{version}/database/collections/{collectionName}/{id}", "PUT")
// @Api(Description="Database")
type UpdateOneRecord struct {
	CodeMashRequestBase
	/** @description The collection (schema) name the record lives in. */
	// @ApiMember(Description="The collection (schema) name the record lives in.", IsRequired=true)
	CollectionName string `json:"collectionName"`
	/** @description The id of the record to update. */
	// @ApiMember(Description="The id of the record to update.", IsRequired=true)
	Id                    string  `json:"id"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The partial update document (applied with $set), as MongoDB extended-JSON. Dotted paths reach nested data: {"address.city":"Vilnius"}, {"lines.2.qty":3}, {"lines.$[].qty":1}, or {"lines.$[line].qty":3} together with ArrayFilters. */
	// @ApiMember(Description="The partial update document (applied with $set), as MongoDB extended-JSON. Dotted paths reach nested data: {\"address.city\":\"Vilnius\"}, {\"lines.2.qty\":3}, {\"lines.$[].qty\":1}, or {\"lines.$[line].qty\":3} together with ArrayFilters.", IsRequired=true)
	Update string `json:"update"`
	/** @description Optional MongoDB arrayFilters — a JSON array of filter documents, one per $[name] identifier used in the Update paths, e.g. [{"line.sku":"A-1"}] for {"lines.$[line].qty":3}. */
	// @ApiMember(Description="Optional MongoDB arrayFilters — a JSON array of filter documents, one per $[name] identifier used in the Update paths, e.g. [{\"line.sku\":\"A-1\"}] for {\"lines.$[line].qty\":3}.")
	ArrayFilters *string `json:"arrayFilters,omitempty"`
	/** @description Optional condition — a MongoDB extended-JSON filter the record must also match to be changed, e.g. {"revision":4}. When the record exists but does not match, nothing is written and the call fails with CM-ERRORS-DATABASE-070 (409). */
	// @ApiMember(Description="Optional condition — a MongoDB extended-JSON filter the record must also match to be changed, e.g. {\"revision\":4}. When the record exists but does not match, nothing is written and the call fails with CM-ERRORS-DATABASE-070 (409).")
	Condition *string `json:"condition,omitempty"`
}

func (UpdateOneRecord) CreateResponse() (r EmptyResponse) { return }
func (UpdateOneRecord) HttpMethod() string                { return "PUT" }

/** @description Delete integration for particular project */
// @Route("/{version}/database/integrations/{Id}", "DELETE")
// @Api(Description="Delete integration for particular project")
type DeleteDatabaseIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Database integration id to delete, from get_database_integrations. */
	// @ApiMember(Description="Database integration id to delete, from get_database_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteDatabaseIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteDatabaseIntegrationRequest) HttpMethod() string                { return "DELETE" }

/** @description Disable integration for particular project */
// @Route("/{version}/database/integrations/{Id}/disable", "PUT")
// @Api(Description="Disable integration for particular project")
type DisableDatabaseIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Database integration id to disable, from get_database_integrations. */
	// @ApiMember(Description="Database integration id to disable, from get_database_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisableDatabaseIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableDatabaseIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Enable integration for particular project */
// @Route("/{version}/database/integrations/{Id}/enable", "PUT")
// @Api(Description="Enable integration for particular project")
type EnableDatabaseIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Database integration id to enable, from get_database_integrations. */
	// @ApiMember(Description="Database integration id to enable, from get_database_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnableDatabaseIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableDatabaseIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Gets integration by specified Id */
// @Route("/{version}/database/integrations/{id}", "GET")
// @Api(Description="Gets integration by specified Id")
type GetDatabaseIntegration struct {
	CodeMashRequestBase
	/** @description Database integration id from get_database_integrations. */
	// @ApiMember(Description="Database integration id from get_database_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (GetDatabaseIntegration) CreateResponse() (r GetDatabaseIntegrationResponse) { return }
func (GetDatabaseIntegration) HttpMethod() string                                 { return "GET" }

/** @description Gets database integrations */
// @Route("/{version}/database/integrations", "GET")
// @Api(Description="Gets database integrations")
type GetDatabaseIntegrations struct {
	CodeMashListPaginationRequestBase
	PagingArgs *PagingArgs `json:"pagingArgs,omitempty"`
}

func (GetDatabaseIntegrations) CreateResponse() (r GetDatabaseIntegrationsResponse) { return }
func (GetDatabaseIntegrations) HttpMethod() string                                  { return "GET" }

/** @description Returns the Flex tiers this account is entitled to pick */
// @Route("/{version}/database/integrations/flex-tiers", "GET")
// @Api(Description="Returns the Flex tiers this account is entitled to pick")
type GetAllowedFlexTiers struct {
	CodeMashRequestBase
}

func (GetAllowedFlexTiers) CreateResponse() (r GetAllowedFlexTiersResponse) { return }
func (GetAllowedFlexTiers) HttpMethod() string                              { return "GET" }

/** @description Returns the IP addresses Norbix connects to databases from, per region */
// @Route("/{version}/database/network-addresses", "GET")
// @Api(Description="Returns the IP addresses Norbix connects to databases from, per region")
type GetNetworkAddresses struct {
	CodeMashRequestBase
	/** @description A Norbix region code, e.g. nb-eu-germany; empty = every region */
	// @ApiMember(Description="A Norbix region code, e.g. nb-eu-germany; empty = every region", ParameterType="query")
	RegionCode *string `json:"regionCode,omitempty"`
}

func (GetNetworkAddresses) CreateResponse() (r GetNetworkAddressesResponse) { return }
func (GetNetworkAddresses) HttpMethod() string                              { return "GET" }

/** @description Saves database integration */
// @Route("/{version}/database/integrations", "POST")
// @Api(Description="Saves database integration")
// @DataContract
type SaveDatabaseIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveDatabaseIntegration) CreateResponse() (r IdResponse) { return }
func (SaveDatabaseIntegration) HttpMethod() string             { return "POST" }

/** @description Sets integration as default */
// @Route("/{version}/database/integrations/{Id}/default", "PUT")
// @Api(Description="Sets integration as default")
type SetDatabaseIntegrationAsDefaultRequest struct {
	CodeMashRequestBase
	/** @description Database integration id to set as default, from get_database_integrations. */
	// @ApiMember(Description="Database integration id to set as default, from get_database_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (SetDatabaseIntegrationAsDefaultRequest) CreateResponse() (r EmptyResponse) { return }
func (SetDatabaseIntegrationAsDefaultRequest) HttpMethod() string                { return "PUT" }

/** @description Test database integration */
// @Route("/{version}/database/integrations/test", "POST")
// @Api(Description="Test database integration")
type TestDatabaseIntegration struct {
	CodeMashRequestBase
	/** @description Database integration id to test, from get_database_integrations. */
	// @ApiMember(Description="Database integration id to test, from get_database_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (TestDatabaseIntegration) CreateResponse() (r TestDatabaseIntegrationResponse) { return }
func (TestDatabaseIntegration) HttpMethod() string                                  { return "POST" }

/** @description Delete saved Mongo aggregation */
// @Route("/{version}/database/aggregates/{Id}", "DELETE")
// @Api(Description="Delete saved Mongo aggregation")
// @DataContract
type DeleteDatabaseAggregateRequest struct {
	CodeMashRequestBase
	/** @description Aggregate id to delete, from get_database_aggregates. */
	// @DataMember
	// @ApiMember(Description="Aggregate id to delete, from get_database_aggregates.", IsRequired=true)
	Id string `json:"id"`
	/** @description Schema id that owns this aggregate, from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id that owns this aggregate, from get_database_schemas.", IsRequired=true)
	SchemaId string `json:"schemaId"`
}

func (DeleteDatabaseAggregateRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteDatabaseAggregateRequest) HttpMethod() string                { return "DELETE" }

/** @description Get saved Mongo aggregation by id */
// @Route("/{version}/database/aggregates/{Id}", "GET")
// @Api(Description="Get saved Mongo aggregation by id")
type GetDatabaseAggregate struct {
	CodeMashRequestBase
	/** @description Aggregate id from get_database_aggregates. */
	// @ApiMember(Description="Aggregate id from get_database_aggregates.", IsRequired=true)
	Id string `json:"id"`
	/** @description Schema id that owns this aggregate, from get_database_schemas. */
	// @ApiMember(Description="Schema id that owns this aggregate, from get_database_schemas.", IsRequired=true)
	SchemaId string `json:"schemaId"`
}

func (GetDatabaseAggregate) CreateResponse() (r GetDatabaseAggregateResponse) { return }
func (GetDatabaseAggregate) HttpMethod() string                               { return "GET" }

/** @description Lists saved Mongo aggregations for a schema */
// @Route("/{version}/database/aggregates", "GET")
// @Api(Description="Lists saved Mongo aggregations for a schema")
type GetDatabaseAggregates struct {
	CodeMashListPaginationRequestBase
	/** @description Schema id whose saved aggregates to list, from get_database_schemas. */
	// @ApiMember(Description="Schema id whose saved aggregates to list, from get_database_schemas.", IsRequired=true)
	SchemaId   string      `json:"schemaId"`
	PagingArgs *PagingArgs `json:"pagingArgs,omitempty"`
}

func (GetDatabaseAggregates) CreateResponse() (r GetDatabaseAggregatesResponse) { return }
func (GetDatabaseAggregates) HttpMethod() string                                { return "GET" }

/** @description Creates or updates a saved Mongo aggregation */
// @Route("/{version}/database/aggregates", "POST")
// @Api(Description="Creates or updates a saved Mongo aggregation")
// @DataContract
type SaveDatabaseAggregateRequest struct {
	CodeMashRequestBase
	/** @description Empty to create a new saved aggregate; set to an existing aggregate id (from get_database_aggregates) to update it. */
	// @DataMember
	// @ApiMember(Description="Empty to create a new saved aggregate; set to an existing aggregate id (from get_database_aggregates) to update it.")
	ViewId *string `json:"viewId,omitempty"`
	/** @description Schema id that owns this aggregate, from get_database_schemas. */
	// @DataMember
	// @ApiMember(Description="Schema id that owns this aggregate, from get_database_schemas.", IsRequired=true)
	SchemaId string `json:"schemaId"`
	/** @description Human-readable display name for the saved aggregate. */
	// @DataMember
	// @ApiMember(Description="Human-readable display name for the saved aggregate.", IsRequired=true)
	DisplayName string `json:"displayName"`
	/** @description Optional free-text description of what the aggregate does. */
	// @DataMember
	// @ApiMember(Description="Optional free-text description of what the aggregate does.")
	Description *string `json:"description,omitempty"`
	/** @description MongoDB aggregation pipeline JSON, optionally containing {TokenKey} placeholders substituted at execute time. */
	// @DataMember
	// @ApiMember(Description="MongoDB aggregation pipeline JSON, optionally containing {TokenKey} placeholders substituted at execute time.", IsRequired=true)
	Pipeline string `json:"pipeline"`
}

func (SaveDatabaseAggregateRequest) CreateResponse() (r IdResponse) { return }
func (SaveDatabaseAggregateRequest) HttpMethod() string             { return "POST" }

/** @description Test-run an aggregation pipeline with caller-supplied tokens */
// @Route("/{version}/database/aggregates/test", "POST")
// @Api(Description="Test-run an aggregation pipeline with caller-supplied tokens")
// @DataContract
type TestDatabaseAggregateRequest struct {
	CodeMashRequestBase
	/** @description Optional database integration id. When omitted, the project's default database integration is used. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id. When omitted, the project's default database integration is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Name of the collection (schema) to run the aggregation against. */
	// @DataMember
	// @ApiMember(Description="Name of the collection (schema) to run the aggregation against.", IsRequired=true)
	CollectionName string `json:"collectionName"`
	/** @description MongoDB aggregation pipeline JSON, optionally containing {TokenKey} placeholders to be substituted from tokens. */
	// @DataMember
	// @ApiMember(Description="MongoDB aggregation pipeline JSON, optionally containing {TokenKey} placeholders to be substituted from tokens.", IsRequired=true)
	Pipeline string `json:"pipeline"`
	/** @description Optional key/value substitutions for {TokenKey} placeholders in the pipeline. */
	// @DataMember
	// @ApiMember(Description="Optional key/value substitutions for {TokenKey} placeholders in the pipeline.")
	Tokens map[string]string `json:"tokens,omitempty"`
}

func (TestDatabaseAggregateRequest) CreateResponse() (r TestDatabaseAggregateResponse) { return }
func (TestDatabaseAggregateRequest) HttpMethod() string                                { return "POST" }

// @Route("/{version}/files/disable", "PUT")
type DisableFiles struct {
	CodeMashRequestBase
}

func (DisableFiles) CreateResponse() (r EmptyResponse) { return }
func (DisableFiles) HttpMethod() string                { return "PUT" }

// @Route("/{version}/files/enable", "PUT")
type EnableFiles struct {
	CodeMashRequestBase
}

func (EnableFiles) CreateResponse() (r EmptyResponse) { return }
func (EnableFiles) HttpMethod() string                { return "PUT" }

// @Route("/{version}/files/triggers/{triggerId}", "DELETE")
// @DataContract
type DeleteFilesTrigger struct {
	DeleteTrigger
}

func (DeleteFilesTrigger) CreateResponse() (r EmptyResponse) { return }
func (DeleteFilesTrigger) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/files/triggers/{triggerId}/disable", "PATCH")
// @DataContract
type DisableFilesTrigger struct {
	DisableTrigger
}

func (DisableFilesTrigger) CreateResponse() (r EmptyResponse) { return }
func (DisableFilesTrigger) HttpMethod() string                { return "PATCH" }

// @Route("/{version}/files/triggers/{triggerId}/enable", "PATCH")
// @DataContract
type EnableFilesTrigger struct {
	EnableTrigger
}

func (EnableFilesTrigger) CreateResponse() (r EmptyResponse) { return }
func (EnableFilesTrigger) HttpMethod() string                { return "PATCH" }

/** @description Gets files trigger by specified Id */
// @Route("/{version}/files/triggers/{id}", "GET")
// @Api(Description="Gets files trigger by specified Id")
type GetFilesTrigger struct {
	GetTrigger
}

func (GetFilesTrigger) CreateResponse() (r GetFilesTriggerResponse) { return }
func (GetFilesTrigger) HttpMethod() string                          { return "GET" }

/** @description Gets files triggers */
// @Route("/{version}/files/triggers", "GET")
// @Api(Description="Gets files triggers")
type GetFilesTriggers struct {
	GetTriggers
}

func (GetFilesTriggers) CreateResponse() (r GetFilesTriggersResponse) { return }
func (GetFilesTriggers) HttpMethod() string                           { return "GET" }

// @Route("/{version}/files/triggers", "POST")
// @DataContract
type SaveFilesTrigger struct {
	SaveTrigger
}

func (SaveFilesTrigger) CreateResponse() (r IdResponse) { return }
func (SaveFilesTrigger) HttpMethod() string             { return "POST" }

// @Route("/{version}/files/integrations/{Id}", "DELETE")
type DeleteFilesIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Files integration id to delete, from get_files_integrations. */
	// @ApiMember(Description="Files integration id to delete, from get_files_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteFilesIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteFilesIntegrationRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/files/integrations/{Id}/disable", "PUT")
type DisableFilesIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Files integration id to disable, from get_files_integrations. */
	// @ApiMember(Description="Files integration id to disable, from get_files_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisableFilesIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableFilesIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/files/integrations/{Id}/enable", "PUT")
type EnableFilesIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Files integration id to enable, from get_files_integrations. */
	// @ApiMember(Description="Files integration id to enable, from get_files_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnableFilesIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableFilesIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Gets integration by specified Id */
// @Route("/{version}/files/integrations/{id}", "GET")
// @Api(Description="Gets integration by specified Id")
type GetFilesIntegration struct {
	CodeMashRequestBase
	/** @description Files integration id to fetch, from get_files_integrations. */
	// @ApiMember(Description="Files integration id to fetch, from get_files_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (GetFilesIntegration) CreateResponse() (r GetFilesIntegrationResponse) { return }
func (GetFilesIntegration) HttpMethod() string                              { return "GET" }

/** @description Gets integrations */
// @Route("/{version}/files/integrations", "GET")
// @Api(Description="Gets integrations")
type GetFilesIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetFilesIntegrations) CreateResponse() (r GetFilesIntegrationsResponse) { return }
func (GetFilesIntegrations) HttpMethod() string                               { return "GET" }

// @Route("/{version}/integrations/{IntegrationId}/secrets", "GET")
type GetIntegrationSecrets struct {
	CodeMashRequestBase
	/** @description The integration id (any module). */
	// @ApiMember(Description="The integration id (any module).", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (GetIntegrationSecrets) CreateResponse() (r GetIntegrationSecretsResponse) { return }
func (GetIntegrationSecrets) HttpMethod() string                                { return "GET" }

// @Route("/{version}/integrations/keyless/setup", "GET")
type GetKeylessIntegrationSetup struct {
	CodeMashRequestBase
	/** @description files, email, code, logs, push, payments or database (logs: aws or azure; push and payments: google; database: atlas). */
	// @ApiMember(Description="files, email, code, logs, push, payments or database (logs: aws or azure; push and payments: google; database: atlas).", IsRequired=true)
	Module string `json:"module"`
	/** @description azure, aws, google or atlas (MongoDB Atlas M10+, module database). */
	// @ApiMember(Description="azure, aws, google or atlas (MongoDB Atlas M10+, module database).", IsRequired=true)
	Cloud string `json:"cloud"`
	/** @description The integration view id; empty = a new one is made for the save. */
	// @ApiMember(Description="The integration view id; empty = a new one is made for the save.")
	IntegrationId *string `json:"integrationId,omitempty"`
}

func (GetKeylessIntegrationSetup) CreateResponse() (r GetKeylessIntegrationSetupResponse) { return }
func (GetKeylessIntegrationSetup) HttpMethod() string                                     { return "GET" }

// @Route("/{version}/integrations/{IntegrationId}/secrets/remove", "POST")
type RemoveIntegrationSecretsRequest struct {
	CodeMashRequestBase
	/** @description The integration id (any module). */
	// @ApiMember(Description="The integration id (any module).", IsRequired=true)
	IntegrationId string `json:"integrationId"`
	/** @description Secret keys to remove, as GET /integrations/{integrationId}/secrets lists them (only optional ones). */
	// @ApiMember(Description="Secret keys to remove, as GET /integrations/{integrationId}/secrets lists them (only optional ones).", IsRequired=true)
	Keys []string `json:"keys"`
}

func (RemoveIntegrationSecretsRequest) CreateResponse() (r IdResponse) { return }
func (RemoveIntegrationSecretsRequest) HttpMethod() string             { return "POST" }

// @Route("/{version}/files/integrations", "POST")
// @DataContract
type SaveFilesIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveFilesIntegration) CreateResponse() (r IdResponse) { return }
func (SaveFilesIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/files/integrations/{Id}/default", "PUT")
type SetFilesIntegrationAsDefaultRequest struct {
	CodeMashRequestBase
	/** @description Files integration id to set as default, from get_files_integrations. */
	// @ApiMember(Description="Files integration id to set as default, from get_files_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (SetFilesIntegrationAsDefaultRequest) CreateResponse() (r EmptyResponse) { return }
func (SetFilesIntegrationAsDefaultRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/files/integrations/test", "POST")
type TestFilesIntegration struct {
	CodeMashRequestBase
	/** @description Integration id, from get_files_integrations. */
	// @ApiMember(Description="Integration id, from get_files_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (TestFilesIntegration) CreateResponse() (r TestFilesIntegrationResponse) { return }
func (TestFilesIntegration) HttpMethod() string                               { return "POST" }

// @Route("/{version}/files/item/by-id/copies", "GET")
type GetFileCopies struct {
	CodeMashRequestBase
	/** @description The files integration id the file is in, from get_files_integrations. */
	// @ApiMember(Description="The files integration id the file is in, from get_files_integrations.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description The file id — nbfl_… as the Files endpoints return it, or its bare UUID. */
	// @ApiMember(Description="The file id — nbfl_… as the Files endpoints return it, or its bare UUID.", IsRequired=true)
	Id string `json:"id"`
}

func (GetFileCopies) CreateResponse() (r GetFileCopiesResponse) { return }
func (GetFileCopies) HttpMethod() string                        { return "GET" }

// @Route("/{version}/files/item/by-id", "GET")
type GetFileById struct {
	CodeMashRequestBase
	/** @description The files integration id to read from, from get_files_integrations. */
	// @ApiMember(Description="The files integration id to read from, from get_files_integrations.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description The file id — nbfl_… as the Files endpoints return it, or its bare UUID. */
	// @ApiMember(Description="The file id — nbfl_… as the Files endpoints return it, or its bare UUID.", IsRequired=true)
	Id string `json:"id"`
}

func (GetFileById) CreateResponse() (r GetFileByIdResponse) { return }
func (GetFileById) HttpMethod() string                      { return "GET" }

// @Route("/{version}/files/item/use", "POST")
type UseFileRequest struct {
	CodeMashRequestBase
	/** @description The files integration the file lives on. */
	// @ApiMember(Description="The files integration the file lives on.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description Path of the file, relative to the integration. */
	// @ApiMember(Description="Path of the file, relative to the integration.", IsRequired=true)
	Path string `json:"path"`
}

func (UseFileRequest) CreateResponse() (r IdResponse) { return }
func (UseFileRequest) HttpMethod() string             { return "POST" }

/** @description Disable email service */
// @Route("/{version}/notifications/email/disable", "PUT")
// @Api(Description="Disable email service")
type DisableEmail struct {
	CodeMashRequestBase
}

func (DisableEmail) CreateResponse() (r EmptyResponse) { return }
func (DisableEmail) HttpMethod() string                { return "PUT" }

/** @description Get email disable dependencies */
// @Route("/{version}/notifications/email/disable-dependencies", "GET")
// @Api(Description="Get email disable dependencies")
type GetEmailDisableDependencies struct {
	CodeMashRequestBase
}

func (GetEmailDisableDependencies) CreateResponse() (r GetNotificationModuleDisableDependenciesResponse) {
	return
}
func (GetEmailDisableDependencies) HttpMethod() string { return "GET" }

/** @description Enable email service */
// @Route("/{version}/notifications/email/enable", "PUT")
// @Api(Description="Enable email service")
type EnableEmail struct {
	CodeMashRequestBase
}

func (EnableEmail) CreateResponse() (r EmptyResponse) { return }
func (EnableEmail) HttpMethod() string                { return "PUT" }

// @Route("/{version}/notifications/email/validation/integrations", "POST")
// @DataContract
type SaveEmailValidationIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration EmailValidationIntegrationRequest `json:"integration"`
}

func (SaveEmailValidationIntegration) CreateResponse() (r IdResponse) { return }
func (SaveEmailValidationIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/notifications/email/validation/integrations/test", "POST")
type TestEmailValidationIntegration struct {
	CodeMashRequestBase
	IntegrationId string `json:"integrationId"`
}

func (TestEmailValidationIntegration) CreateResponse() (r TestEmailValidationIntegrationResponse) {
	return
}
func (TestEmailValidationIntegration) HttpMethod() string { return "POST" }

/** @description Attach a file to an email template */
// @Route("/{version}/notifications/email/templates/attachments", "POST")
// @Api(Description="Attach a file to an email template")
type AttachFileToTemplateRequest struct {
	CodeMashRequestBase
	/** @description Optional language code to scope the attachment to a single translation. Omit to attach at the template level. */
	// @ApiMember(Description="Optional language code to scope the attachment to a single translation. Omit to attach at the template level.")
	Language *string `json:"language,omitempty"`
	/** @description The email template id to attach the file to. Get it from get_email_templates. */
	// @ApiMember(Description="The email template id to attach the file to. Get it from get_email_templates.", IsRequired=true)
	TemplateId string `json:"templateId"`
	/** @description The file resource reference to attach (from a prior file upload). */
	// @ApiMember(Description="The file resource reference to attach (from a prior file upload).", IsRequired=true)
	FileRef FileResourceRefDto `json:"fileRef"`
}

func (AttachFileToTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (AttachFileToTemplateRequest) HttpMethod() string                { return "POST" }

/** @description Create an email template */
// @Route("/{version}/notifications/email/templates", "POST")
// @Api(Description="Create an email template")
type CreateEmailTemplateRequest struct {
	SaveEmailTemplate
}

func (CreateEmailTemplateRequest) CreateResponse() (r IdResponse) { return }
func (CreateEmailTemplateRequest) HttpMethod() string             { return "POST" }

/** @description Delete an email template */
// @Route("/{version}/notifications/email/templates/{Id}", "DELETE")
// @Api(Description="Delete an email template")
type DeleteEmailTemplateRequest struct {
	CodeMashRequestBase
	/** @description The email template id to delete. Get it from get_email_templates. */
	// @ApiMember(Description="The email template id to delete. Get it from get_email_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteEmailTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteEmailTemplateRequest) HttpMethod() string                { return "DELETE" }

/** @description Get an email template */
// @Route("/{version}/notifications/email/templates/{id}", "GET")
// @Api(Description="Get an email template")
type GetEmailTemplate struct {
	CodeMashRequestBase
	/** @description The email template id to fetch. Get it from get_email_templates. */
	// @ApiMember(Description="The email template id to fetch. Get it from get_email_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (GetEmailTemplate) CreateResponse() (r GetEmailTemplateResponse) { return }
func (GetEmailTemplate) HttpMethod() string                           { return "GET" }

/** @description Gets email templates */
// @Route("/{version}/notifications/email/templates", "GET")
// @Api(Description="Gets email templates")
type GetEmailTemplates struct {
	CodeMashListPaginationRequestBase
	/** @description Set true to include archived templates. */
	// @ApiMember(Description="Set true to include archived templates.")
	ShowArchived *bool `json:"showArchived,omitempty"`
	/** @description Optional: return only the template with this id. */
	// @ApiMember(Description="Optional: return only the template with this id.")
	TemplateId *string `json:"templateId,omitempty"`
}

func (GetEmailTemplates) CreateResponse() (r GetEmailTemplatesResponse) { return }
func (GetEmailTemplates) HttpMethod() string                            { return "GET" }

/** @description Render MJML email template */
// @Route("/{version}/notifications/email/templates/mjml", "POST")
// @Api(Description="Render MJML email template")
type GetMjml struct {
	CodeMashRequestBase
	/** @description The MJML/Razor template source code to render. */
	// @ApiMember(Description="The MJML/Razor template source code to render.", IsRequired=true)
	Code string `json:"code"`
	/** @description Optional token values to bind into the template while rendering. */
	// @ApiMember(Description="Optional token values to bind into the template while rendering.")
	Tokens []TokenMappingDto `json:"tokens,omitempty"`
	/** @description Set true when rendering for a preview (vs. a final save), to affect how missing tokens are handled. */
	// @ApiMember(Description="Set true when rendering for a preview (vs. a final save), to affect how missing tokens are handled.")
	IsForPreview bool `json:"isForPreview,omitempty"`
	/** @description Membership trigger preview: the project user (usr_…) the simulated event is about — the 'Registered user'. Set = the event's User.* tokens and every New / Old binding in Tokens are resolved as the trigger send resolves them. */
	// @ApiMember(Description="Membership trigger preview: the project user (usr_…) the simulated event is about — the 'Registered user'. Set = the event's User.* tokens and every New / Old binding in Tokens are resolved as the trigger send resolves them.")
	TriggerSubjectUserId *string `json:"triggerSubjectUserId,omitempty"`
	/** @description Membership trigger preview: the same person before the change (Old.User.* tokens), for update events. */
	// @ApiMember(Description="Membership trigger preview: the same person before the change (Old.User.* tokens), for update events.")
	TriggerSubjectBeforeUserId *string `json:"triggerSubjectBeforeUserId,omitempty"`
}

func (GetMjml) CreateResponse() (r GetHtmlFromMjmlResponse) { return }
func (GetMjml) HttpMethod() string                          { return "POST" }

/** @description Get a system email template */
// @Route("/{version}/notifications/email/system-templates/{id}", "GET")
// @Api(Description="Get a system email template")
type GetSystemEmailTemplate struct {
	CodeMashRequestBase
	/** @description The system email template id to fetch. Get it from get_system_email_templates. */
	// @ApiMember(Description="The system email template id to fetch. Get it from get_system_email_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (GetSystemEmailTemplate) CreateResponse() (r GetSystemEmailTemplateResponse) { return }
func (GetSystemEmailTemplate) HttpMethod() string                                 { return "GET" }

/** @description Get system email templates */
// @Route("/{version}/notifications/email/system-templates", "GET")
// @Api(Description="Get system email templates")
type GetSystemEmailTemplates struct {
	CodeMashListPaginationRequestBase
	/** @description Optional group tags to filter templates by (e.g. newsletter, onboarding). */
	// @ApiMember(Description="Optional group tags to filter templates by (e.g. newsletter, onboarding).")
	GroupTags []string `json:"groupTags,omitempty"`
	/** @description Optional visual themes to filter templates by. */
	// @ApiMember(Description="Optional visual themes to filter templates by.")
	Themes []string `json:"themes,omitempty"`
	/** @description Optional communication channel to filter templates by (e.g. Transactional, Marketing). */
	// @ApiMember(Description="Optional communication channel to filter templates by (e.g. Transactional, Marketing).")
	CommunicationChannel *CommunicationChannel `json:"communicationChannel,omitempty"`
	/** @description Optional trigger type to filter templates that are designed for a specific automated trigger. */
	// @ApiMember(Description="Optional trigger type to filter templates that are designed for a specific automated trigger.")
	ForTrigger *TriggerType `json:"forTrigger,omitempty"`
}

func (GetSystemEmailTemplates) CreateResponse() (r GetSystemEmailTemplatesResponse) { return }
func (GetSystemEmailTemplates) HttpMethod() string                                  { return "GET" }

/** @description Gets the tokens used by an email template */
// @Route("/{version}/notifications/email/templates/{id}/tokens", "GET")
// @Api(Description="Gets the tokens used by an email template")
type GetEmailTemplateAvailableTokens struct {
	CodeMashRequestBase
	/** @description Template id from get_email_templates. */
	// @ApiMember(Description="Template id from get_email_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (GetEmailTemplateAvailableTokens) CreateResponse() (r GetEmailTemplateAvailableTokensResponse) {
	return
}
func (GetEmailTemplateAvailableTokens) HttpMethod() string { return "GET" }

/** @description Update an email template */
// @Route("/{version}/notifications/email/templates", "PUT")
// @Api(Description="Update an email template")
type UpdateEmailTemplateRequest struct {
	SaveEmailTemplate
	/** @description The email template id to update. Get it from get_email_templates. */
	// @ApiMember(Description="The email template id to update. Get it from get_email_templates.", IsRequired=true)
	ViewId string `json:"viewId"`
}

func (UpdateEmailTemplateRequest) CreateResponse() (r IdResponse) { return }
func (UpdateEmailTemplateRequest) HttpMethod() string             { return "PUT" }

/** @description Delete an email signature */
// @Route("/{version}/notifications/email/signatures/{id}", "DELETE")
// @Api(Description="Delete an email signature")
type DeleteEmailSignature struct {
	CodeMashRequestBase
	/** @description The email signature id to delete. Get it from get_email_signatures. */
	// @ApiMember(Description="The email signature id to delete. Get it from get_email_signatures.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteEmailSignature) CreateResponse() (r EmptyResponse) { return }
func (DeleteEmailSignature) HttpMethod() string                { return "DELETE" }

/** @description Get an email signature */
// @Route("/{version}/notifications/email/signatures/{id}", "GET")
// @Api(Description="Get an email signature")
type GetEmailSignature struct {
	CodeMashRequestBase
	/** @description The email signature id to fetch. Get it from get_email_signatures. */
	// @ApiMember(Description="The email signature id to fetch. Get it from get_email_signatures.", IsRequired=true)
	Id string `json:"id"`
}

func (GetEmailSignature) CreateResponse() (r GetEmailSignatureResponse) { return }
func (GetEmailSignature) HttpMethod() string                            { return "GET" }

/** @description Get email signatures */
// @Route("/{version}/notifications/email/signatures", "GET")
// @Api(Description="Get email signatures")
type GetEmailSignatures struct {
	CodeMashListPaginationRequestBase
}

func (GetEmailSignatures) CreateResponse() (r GetEmailSignaturesResponse) { return }
func (GetEmailSignatures) HttpMethod() string                             { return "GET" }

/** @description Save an email signature */
// @Route("/{version}/notifications/email/signatures", "POST")
// @Api(Description="Save an email signature")
type SaveEmailSignatureRequest struct {
	CodeMashRequestBase
	/** @description The signature id to update. Omit to create a new signature. Get it from get_email_signatures. */
	// @ApiMember(Description="The signature id to update. Omit to create a new signature. Get it from get_email_signatures.")
	ViewId *string `json:"viewId,omitempty"`
	/** @description The display name of the signature. */
	// @ApiMember(Description="The display name of the signature.", IsRequired=true)
	DisplayName string `json:"displayName"`
	/** @description The per-language content translations for this signature. */
	// @ApiMember(Description="The per-language content translations for this signature.", IsRequired=true)
	Translations []TranslationDto `json:"translations"`
}

func (SaveEmailSignatureRequest) CreateResponse() (r IdResponse) { return }
func (SaveEmailSignatureRequest) HttpMethod() string             { return "POST" }

/** @description Switches email click ids on or off. When on, every web link in the project's marketing emails gets ?nblid=<click id>. Clicks come back only from sites you own: your pages, server logs or analytics hand the nblid back with POST /notifications/email/clicks. */
// @Route("/{version}/notifications/email/settings/click-tracking", "PATCH")
// @Api(Description="Switches email click ids on or off. When on, every web link in the project's marketing emails gets ?nblid=<click id>. Clicks come back only from sites you own: your pages, server logs or analytics hand the nblid back with POST /notifications/email/clicks.")
type UpdateEmailClickTracking struct {
	CodeMashRequestBase
	/** @description true: links of marketing emails get ?nblid=<click id>. false: links are sent as written. */
	// @ApiMember(Description="true: links of marketing emails get ?nblid=<click id>. false: links are sent as written.", IsRequired=true)
	Enabled bool `json:"enabled"`
}

func (UpdateEmailClickTracking) CreateResponse() (r EmptyResponse) { return }
func (UpdateEmailClickTracking) HttpMethod() string                { return "PATCH" }

/** @description Get email settings */
// @Route("/{version}/notifications/email/settings", "GET")
// @Api(Description="Get email settings")
type GetEmailSettings struct {
	CodeMashRequestBase
	/** @description Unused legacy field; leave empty. */
	// @ApiMember(Description="Unused legacy field; leave empty.")
	Id string `json:"id"`
}

func (GetEmailSettings) CreateResponse() (r GetEmailSettingsResponse) { return }
func (GetEmailSettings) HttpMethod() string                           { return "GET" }

/** @description Confirm human delivery of a test email */
// @Route("/{version}/notifications/email/integrations/confirm-human-delivery", "POST")
// @Api(Description="Confirm human delivery of a test email")
// @DataContract
type ConfirmEmailIntegrationHumanDeliveryRequest struct {
	CodeMashRequestBase
	/** @description The email integration id the test delivery was confirmed for. Get it from get_email_integrations. */
	// @DataMember
	// @ApiMember(Description="The email integration id the test delivery was confirmed for. Get it from get_email_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (ConfirmEmailIntegrationHumanDeliveryRequest) CreateResponse() (r EmptyResponse) { return }
func (ConfirmEmailIntegrationHumanDeliveryRequest) HttpMethod() string                { return "POST" }

/** @description Delete an email integration */
// @Route("/{version}/notifications/email/integrations/{Id}", "DELETE")
// @Api(Description="Delete an email integration")
type DeleteEmailIntegration struct {
	CodeMashRequestBase
	/** @description The email integration id to delete. Get it from get_email_integrations. */
	// @ApiMember(Description="The email integration id to delete. Get it from get_email_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteEmailIntegration) CreateResponse() (r EmptyResponse) { return }
func (DeleteEmailIntegration) HttpMethod() string                { return "DELETE" }

/** @description Disable an email integration */
// @Route("/{version}/notifications/email/integrations/{Id}/disable", "PUT")
// @Api(Description="Disable an email integration")
type DisableEmailIntegration struct {
	CodeMashRequestBase
	/** @description The email integration id to disable. Get it from get_email_integrations. */
	// @ApiMember(Description="The email integration id to disable. Get it from get_email_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisableEmailIntegration) CreateResponse() (r EmptyResponse) { return }
func (DisableEmailIntegration) HttpMethod() string                { return "PUT" }

/** @description Check email integration domain health */
// @Route("/{version}/notifications/email/integrations/domain-health", "POST")
// @Api(Description="Check email integration domain health")
// @DataContract
type CheckEmailIntegrationDomainHealthRequest struct {
	CodeMashRequestBase
	/** @description The email integration id to check DNS health for. Get it from get_email_integrations. */
	// @DataMember
	// @ApiMember(Description="The email integration id to check DNS health for. Get it from get_email_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (CheckEmailIntegrationDomainHealthRequest) CreateResponse() (r CheckEmailIntegrationDomainHealthResponse) {
	return
}
func (CheckEmailIntegrationDomainHealthRequest) HttpMethod() string { return "POST" }

/** @description Enable an email integration */
// @Route("/{version}/notifications/email/integrations/{Id}/enable", "PUT")
// @Api(Description="Enable an email integration")
type EnableEmailIntegration struct {
	CodeMashRequestBase
	/** @description The email integration id to enable. Get it from get_email_integrations. */
	// @ApiMember(Description="The email integration id to enable. Get it from get_email_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnableEmailIntegration) CreateResponse() (r EmptyResponse) { return }
func (EnableEmailIntegration) HttpMethod() string                { return "PUT" }

/** @description Get an email integration */
// @Route("/{version}/notifications/email/integrations/{id}", "GET")
// @Api(Description="Get an email integration")
type GetEmailIntegration struct {
	CodeMashRequestBase
	/** @description The email integration id to fetch. Get it from get_email_integrations. */
	// @ApiMember(Description="The email integration id to fetch. Get it from get_email_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (GetEmailIntegration) CreateResponse() (r GetEmailIntegrationResponse) { return }
func (GetEmailIntegration) HttpMethod() string                              { return "GET" }

/** @description Gets email integrations */
// @Route("/{version}/notifications/email/integrations", "GET")
// @Api(Description="Gets email integrations")
type GetEmailIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetEmailIntegrations) CreateResponse() (r GetEmailIntegrationsResponse) { return }
func (GetEmailIntegrations) HttpMethod() string                               { return "GET" }

// @Route("/{version}/notifications/email/integrations", "POST")
// @DataContract
type SaveEmailIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveEmailIntegration) CreateResponse() (r IdResponse) { return }
func (SaveEmailIntegration) HttpMethod() string             { return "POST" }

/** @description Set an email integration as default */
// @Route("/{version}/notifications/email/integrations/{Id}/default", "PUT")
// @Api(Description="Set an email integration as default")
type SetEmailsIntegrationAsDefault struct {
	CodeMashRequestBase
	/** @description The email integration id to set as default. Get it from get_email_integrations. */
	// @ApiMember(Description="The email integration id to set as default. Get it from get_email_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (SetEmailsIntegrationAsDefault) CreateResponse() (r EmptyResponse) { return }
func (SetEmailsIntegrationAsDefault) HttpMethod() string                { return "PUT" }

/** @description Test an email integration */
// @Route("/{version}/notifications/email/integrations/test", "POST")
// @Api(Description="Test an email integration")
type TestEmailIntegration struct {
	CodeMashRequestBase
	/** @description The email integration id to test. Get it from get_email_integrations. */
	// @ApiMember(Description="The email integration id to test. Get it from get_email_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
	/** @description The recipient email address to send the test email to. */
	// @ApiMember(Description="The recipient email address to send the test email to.", IsRequired=true)
	To string `json:"to"`
}

func (TestEmailIntegration) CreateResponse() (r TestEmailIntegrationResponse) { return }
func (TestEmailIntegration) HttpMethod() string                               { return "POST" }

/** @description Archive an email template */
// @Route("/{version}/notifications/email/templates/{Id}/archive", "PUT")
// @Api(Description="Archive an email template")
type ArchiveEmailTemplateRequest struct {
	CodeMashRequestBase
	/** @description The email template id to archive. Get it from get_email_templates. */
	// @ApiMember(Description="The email template id to archive. Get it from get_email_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (ArchiveEmailTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (ArchiveEmailTemplateRequest) HttpMethod() string                { return "PUT" }

/** @description Clone an email template */
// @Route("/{version}/notifications/email/templates/{Id}/clone", "POST")
// @Api(Description="Clone an email template")
type CloneEmailTemplateRequest struct {
	CodeMashRequestBase
	/** @description The email template id to clone. Get it from get_email_templates. */
	// @ApiMember(Description="The email template id to clone. Get it from get_email_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (CloneEmailTemplateRequest) CreateResponse() (r IdResponse) { return }
func (CloneEmailTemplateRequest) HttpMethod() string             { return "POST" }

/** @description Un-archive an email template */
// @Route("/{version}/notifications/email/templates/{Id}/unarchive", "PUT")
// @Api(Description="Un-archive an email template")
type UnArchiveEmailTemplateRequest struct {
	CodeMashRequestBase
	/** @description The email template id to unarchive. Get it from get_email_templates. */
	// @ApiMember(Description="The email template id to unarchive. Get it from get_email_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (UnArchiveEmailTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (UnArchiveEmailTemplateRequest) HttpMethod() string                { return "PUT" }

/** @description Delete an email footer */
// @Route("/{version}/notifications/email/footers/{id}", "DELETE")
// @Api(Description="Delete an email footer")
type DeleteEmailFooter struct {
	CodeMashRequestBase
	/** @description The email footer id to delete. Get it from get_email_footers. */
	// @ApiMember(Description="The email footer id to delete. Get it from get_email_footers.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteEmailFooter) CreateResponse() (r EmptyResponse) { return }
func (DeleteEmailFooter) HttpMethod() string                { return "DELETE" }

/** @description Get an email footer */
// @Route("/{version}/notifications/email/footers/{id}", "GET")
// @Api(Description="Get an email footer")
type GetEmailFooter struct {
	CodeMashRequestBase
	/** @description The email footer id to fetch. Get it from get_email_footers. */
	// @ApiMember(Description="The email footer id to fetch. Get it from get_email_footers.", IsRequired=true)
	Id string `json:"id"`
}

func (GetEmailFooter) CreateResponse() (r GetEmailFooterResponse) { return }
func (GetEmailFooter) HttpMethod() string                         { return "GET" }

/** @description Get email footers */
// @Route("/{version}/notifications/email/footers", "GET")
// @Api(Description="Get email footers")
type GetEmailFooters struct {
	CodeMashListPaginationRequestBase
}

func (GetEmailFooters) CreateResponse() (r GetEmailFootersResponse) { return }
func (GetEmailFooters) HttpMethod() string                          { return "GET" }

/** @description Save an email footer */
// @Route("/{version}/notifications/email/footers", "POST")
// @Api(Description="Save an email footer")
type SaveEmailFooterRequest struct {
	CodeMashRequestBase
	/** @description The footer id to update. Omit to create a new footer. Get it from get_email_footers. */
	// @ApiMember(Description="The footer id to update. Omit to create a new footer. Get it from get_email_footers.")
	ViewId *string `json:"viewId,omitempty"`
	/** @description The display name of the footer. */
	// @ApiMember(Description="The display name of the footer.", IsRequired=true)
	DisplayName string `json:"displayName"`
	/** @description The per-language content translations for this footer. */
	// @ApiMember(Description="The per-language content translations for this footer.", IsRequired=true)
	Translations []TranslationDto `json:"translations"`
}

func (SaveEmailFooterRequest) CreateResponse() (r IdResponse) { return }
func (SaveEmailFooterRequest) HttpMethod() string             { return "POST" }

/** @description This endpoint implements the RFC 8058 one-click unsubscribe flow used by mailbox providers. */
// @Route("/{version}/email/one-click-unsubscribe", "POST")
// @Api(Description="This endpoint implements the RFC 8058 one-click unsubscribe flow used by mailbox providers.")
// @DataContract
type OneClickUnsubscribeRequest struct {
	RequestBase
	/** @description Encrypted unsubscribe token. The campaign batcher embedded this value in the List-Unsubscribe header. */
	// @DataMember
	// @ApiMember(Description="Encrypted unsubscribe token. The campaign batcher embedded this value in the List-Unsubscribe header.", IsRequired=true, Name="token", ParameterType="query")
	Token string `json:"token"`
}

func (OneClickUnsubscribeRequest) CreateResponse() (r EmptyResponse) { return }
func (OneClickUnsubscribeRequest) HttpMethod() string                { return "POST" }

/** @description Read the marketing e-mail preferences of the person a signed unsubscribe link belongs to. No sign-in: the link is the key. */
// @Route("/{version}/email/preferences", "GET")
// @Api(Description="Read the marketing e-mail preferences of the person a signed unsubscribe link belongs to. No sign-in: the link is the key.")
// @DataContract
type GetEmailPreferencesByLinkRequest struct {
	RequestBase
	/** @description The signed unsubscribe link token from the e-mail's Preferences or Unsubscribe link. */
	// @DataMember
	// @ApiMember(Description="The signed unsubscribe link token from the e-mail's Preferences or Unsubscribe link.", IsRequired=true, Name="token", ParameterType="query")
	Token string `json:"token"`
}

func (GetEmailPreferencesByLinkRequest) CreateResponse() (r GetEmailPreferencesByLinkResponse) {
	return
}
func (GetEmailPreferencesByLinkRequest) HttpMethod() string { return "GET" }

/** @description Records email clicks handed back with their click ids (nblid). */
// @Route("/{version}/notifications/email/clicks", "POST")
// @Api(Description="Records email clicks handed back with their click ids (nblid).")
// @DataContract
type RecordEmailClicksRequest struct {
	CodeMashRequestBase
	/** @description 1 to 500 clicks. */
	// @DataMember
	// @ApiMember(Description="1 to 500 clicks.", IsRequired=true)
	Clicks []EmailClickDto `json:"clicks"`
}

func (RecordEmailClicksRequest) CreateResponse() (r RecordEmailClicksResponse) { return }
func (RecordEmailClicksRequest) HttpMethod() string                            { return "POST" }

/** @description Disable SMS service */
// @Route("/{version}/notifications/sms/disable", "PUT")
// @Api(Description="Disable SMS service")
type DisableSms struct {
	CodeMashRequestBase
}

func (DisableSms) CreateResponse() (r EmptyResponse) { return }
func (DisableSms) HttpMethod() string                { return "PUT" }

/** @description Lists SMS-module dependencies shown before disable */
// @Route("/{version}/notifications/sms/disable-dependencies", "GET")
// @Api(Description="Lists SMS-module dependencies shown before disable")
type GetSmsDisableDependencies struct {
	CodeMashRequestBase
}

func (GetSmsDisableDependencies) CreateResponse() (r GetNotificationModuleDisableDependenciesResponse) {
	return
}
func (GetSmsDisableDependencies) HttpMethod() string { return "GET" }

/** @description Enable SMS service */
// @Route("/{version}/notifications/sms/enable", "PUT")
// @Api(Description="Enable SMS service")
type EnableSms struct {
	CodeMashRequestBase
}

func (EnableSms) CreateResponse() (r EmptyResponse) { return }
func (EnableSms) HttpMethod() string                { return "PUT" }

/** @description Archives sms template */
// @Route("/{version}/notifications/sms/templates/{Id}/archive", "PUT")
// @Api(Description="Archives sms template")
type ArchiveSmsTemplateRequest struct {
	CodeMashRequestBase
	/** @description The SMS template id to archive. Get it from get_sms_templates. */
	// @ApiMember(Description="The SMS template id to archive. Get it from get_sms_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (ArchiveSmsTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (ArchiveSmsTemplateRequest) HttpMethod() string                { return "PUT" }

/** @description Clones sms template */
// @Route("/{version}/notifications/sms/templates/{Id}/clone", "POST")
// @Api(Description="Clones sms template")
type CloneSmsTemplateRequest struct {
	CodeMashRequestBase
	/** @description The SMS template id to clone. Get it from get_sms_templates. */
	// @ApiMember(Description="The SMS template id to clone. Get it from get_sms_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (CloneSmsTemplateRequest) CreateResponse() (r IdResponse) { return }
func (CloneSmsTemplateRequest) HttpMethod() string             { return "POST" }

/** @description Create SMS template */
// @Route("/{version}/notifications/sms/templates", "POST")
// @Api(Description="Create SMS template")
type CreateSmsTemplateRequest struct {
	SaveSmsTemplate
}

func (CreateSmsTemplateRequest) CreateResponse() (r IdResponse) { return }
func (CreateSmsTemplateRequest) HttpMethod() string             { return "POST" }

/** @description Delete Sms Template for particular project */
// @Route("/{version}/notifications/sms/templates/{Id}", "DELETE")
// @Api(Description="Delete Sms Template for particular project")
type DeleteSmsTemplateRequest struct {
	CodeMashRequestBase
	/** @description The SMS template id to delete. Get it from get_sms_templates. */
	// @ApiMember(Description="The SMS template id to delete. Get it from get_sms_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteSmsTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteSmsTemplateRequest) HttpMethod() string                { return "DELETE" }

/** @description Gets sms template by id */
// @Route("/{version}/notifications/sms/templates/{id}", "GET")
// @Api(Description="Gets sms template by id")
type GetSmsTemplate struct {
	CodeMashRequestBase
	/** @description The SMS template id to fetch. Get it from get_sms_templates. */
	// @ApiMember(Description="The SMS template id to fetch. Get it from get_sms_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (GetSmsTemplate) CreateResponse() (r GetSmsTemplateResponse) { return }
func (GetSmsTemplate) HttpMethod() string                         { return "GET" }

/** @description Gets sms templates */
// @Route("/{version}/notifications/sms/templates", "GET")
// @Api(Description="Gets sms templates")
type GetSmsTemplates struct {
	CodeMashListPaginationRequestBase
	/** @description Set true to include archived templates. */
	// @ApiMember(Description="Set true to include archived templates.")
	ShowArchived *bool `json:"showArchived,omitempty"`
	/** @description Optional: return only the template with this id. */
	// @ApiMember(Description="Optional: return only the template with this id.")
	TemplateId *string `json:"templateId,omitempty"`
}

func (GetSmsTemplates) CreateResponse() (r GetSmsTemplatesResponse) { return }
func (GetSmsTemplates) HttpMethod() string                          { return "GET" }

/** @description Goes through the Sms template and returns all the tokens that are used in the template translations */
// @Route("/{version}/notifications/sms/templates/{id}/tokens", "GET")
// @Api(Description="Goes through the Sms template and returns all the tokens that are used in the template translations")
type GetSmsMessageContentTokens struct {
	CodeMashRequestBase
	/** @description The SMS template id. Get it from get_sms_templates. */
	// @ApiMember(Description="The SMS template id. Get it from get_sms_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (GetSmsMessageContentTokens) CreateResponse() (r GetSmsMessageContentTokensResponse) { return }
func (GetSmsMessageContentTokens) HttpMethod() string                                     { return "GET" }

/** @description Runs the SMS Razor template, returns the bound text or the list of unresolved tokens. */
// @Route("/{version}/notifications/sms/templates/render", "POST")
// @Api(Description="Runs the SMS Razor template, returns the bound text or the list of unresolved tokens.")
type RenderSms struct {
	CodeMashRequestBase
	/** @description The Razor SMS template code to render. */
	// @ApiMember(Description="The Razor SMS template code to render.")
	Code string `json:"code"`
	/** @description Token name/value pairs to bind into the template. */
	// @ApiMember(Description="Token name/value pairs to bind into the template.")
	Tokens []TokenMappingDto `json:"tokens,omitempty"`
	/** @description Set true when rendering for a preview (relaxes some validation). */
	// @ApiMember(Description="Set true when rendering for a preview (relaxes some validation).")
	IsForPreview bool `json:"isForPreview,omitempty"`
}

func (RenderSms) CreateResponse() (r RenderSmsTextResponse) { return }
func (RenderSms) HttpMethod() string                        { return "POST" }

/** @description Un-archives sms template */
// @Route("/{version}/notifications/sms/templates/{Id}/unarchive", "PUT")
// @Api(Description="Un-archives sms template")
type UnArchiveSmsTemplateRequest struct {
	CodeMashRequestBase
	/** @description The SMS template id to unarchive. */
	// @ApiMember(Description="The SMS template id to unarchive.", IsRequired=true)
	Id string `json:"id"`
}

func (UnArchiveSmsTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (UnArchiveSmsTemplateRequest) HttpMethod() string                { return "PUT" }

/** @description Edit sms template */
// @Route("/{version}/notifications/sms/templates", "PUT")
// @Api(Description="Edit sms template")
type UpdateSmsTemplateRequest struct {
	SaveSmsTemplate
	/** @description The SMS template id to update. Get it from get_sms_templates. */
	// @ApiMember(Description="The SMS template id to update. Get it from get_sms_templates.", IsRequired=true)
	ViewId string `json:"viewId"`
}

func (UpdateSmsTemplateRequest) CreateResponse() (r IdResponse) { return }
func (UpdateSmsTemplateRequest) HttpMethod() string             { return "PUT" }

/** @description Gets SMS settings */
// @Route("/{version}/notifications/sms/settings", "GET")
// @Api(Description="Gets SMS settings")
type GetSmsSettings struct {
	CodeMashRequestBase
	/** @description Unused legacy parameter; leave empty. */
	// @ApiMember(Description="Unused legacy parameter; leave empty.")
	Id string `json:"id"`
}

func (GetSmsSettings) CreateResponse() (r GetSmsSettingsResponse) { return }
func (GetSmsSettings) HttpMethod() string                         { return "GET" }

/** @description Confirm that you received the test SMS delivery. */
// @Route("/{version}/notifications/sms/integrations/confirm-human-delivery", "POST")
// @Api(Description="Confirm that you received the test SMS delivery.")
// @DataContract
type ConfirmSmsIntegrationHumanDeliveryRequest struct {
	CodeMashRequestBase
	/** @description The SMS integration id being verified. Get it from get_sms_integrations. */
	// @DataMember
	// @ApiMember(Description="The SMS integration id being verified. Get it from get_sms_integrations.")
	IntegrationId string `json:"integrationId"`
}

func (ConfirmSmsIntegrationHumanDeliveryRequest) CreateResponse() (r EmptyResponse) { return }
func (ConfirmSmsIntegrationHumanDeliveryRequest) HttpMethod() string                { return "POST" }

/** @description Delete integration for particular project */
// @Route("/{version}/notifications/sms/integrations/{Id}", "DELETE")
// @Api(Description="Delete integration for particular project")
type DeleteSmsIntegrationRequest struct {
	CodeMashRequestBase
	/** @description The SMS integration id to delete. Get it from get_sms_integrations. */
	// @ApiMember(Description="The SMS integration id to delete. Get it from get_sms_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteSmsIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteSmsIntegrationRequest) HttpMethod() string                { return "DELETE" }

/** @description Disable integration for particular project */
// @Route("/{version}/notifications/sms/integrations/{Id}/disable", "PUT")
// @Api(Description="Disable integration for particular project")
type DisableSmsIntegrationRequest struct {
	CodeMashRequestBase
	/** @description The SMS integration id to disable. Get it from get_sms_integrations. */
	// @ApiMember(Description="The SMS integration id to disable. Get it from get_sms_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisableSmsIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableSmsIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Enable integration for particular project */
// @Route("/{version}/notifications/sms/integrations/{Id}/enable", "PUT")
// @Api(Description="Enable integration for particular project")
type EnableSmsIntegrationRequest struct {
	CodeMashRequestBase
	/** @description The SMS integration id to enable. Get it from get_sms_integrations. */
	// @ApiMember(Description="The SMS integration id to enable. Get it from get_sms_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnableSmsIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableSmsIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Gets integration by specified Id */
// @Route("/{version}/notifications/sms/integrations/{id}", "GET")
// @Api(Description="Gets integration by specified Id")
type GetSmsIntegration struct {
	CodeMashRequestBase
	/** @description The SMS integration id to fetch. Get it from get_sms_integrations. */
	// @ApiMember(Description="The SMS integration id to fetch. Get it from get_sms_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (GetSmsIntegration) CreateResponse() (r GetSmsIntegrationResponse) { return }
func (GetSmsIntegration) HttpMethod() string                            { return "GET" }

/** @description Gets sms integrations */
// @Route("/{version}/notifications/sms/integrations", "GET")
// @Api(Description="Gets sms integrations")
type GetSmsIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetSmsIntegrations) CreateResponse() (r GetSmsIntegrationsResponse) { return }
func (GetSmsIntegrations) HttpMethod() string                             { return "GET" }

// @Route("/{version}/notifications/sms/integrations", "POST")
// @DataContract
type SaveSmsIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveSmsIntegration) CreateResponse() (r IdResponse) { return }
func (SaveSmsIntegration) HttpMethod() string             { return "POST" }

/** @description Sets integration as default */
// @Route("/{version}/notifications/sms/integrations/{Id}/default", "PUT")
// @Api(Description="Sets integration as default")
type SetSmsIntegrationAsDefaultRequest struct {
	CodeMashRequestBase
	/** @description The SMS integration id to set as default. Get it from get_sms_integrations. */
	// @ApiMember(Description="The SMS integration id to set as default. Get it from get_sms_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (SetSmsIntegrationAsDefaultRequest) CreateResponse() (r EmptyResponse) { return }
func (SetSmsIntegrationAsDefaultRequest) HttpMethod() string                { return "PUT" }

/** @description Test SMS integration */
// @Route("/{version}/notifications/sms/integrations/test", "POST")
// @Api(Description="Test SMS integration")
type TestSmsIntegration struct {
	CodeMashRequestBase
	/** @description The SMS integration id to test. Get it from get_sms_integrations. */
	// @ApiMember(Description="The SMS integration id to test. Get it from get_sms_integrations.")
	IntegrationId string `json:"integrationId"`
	/** @description Optional phone number (international format) to send the test SMS to. */
	// @ApiMember(Description="Optional phone number (international format) to send the test SMS to.")
	To *string `json:"to,omitempty"`
}

func (TestSmsIntegration) CreateResponse() (r TestSmsIntegrationResponse) { return }
func (TestSmsIntegration) HttpMethod() string                             { return "POST" }

// @Route("/{version}/code/workflows", "PUT")
// @DataContract
type SaveCodeWorkflow struct {
	CodeMashRequestBase
	/** @description The definition (JSON Schema v1 from GET /code/workflows/schema). */
	// @DataMember
	// @ApiMember(Description="The definition (JSON Schema v1 from GET /code/workflows/schema).", IsRequired=true)
	Definition WorkflowDefinitionDto `json:"definition"`
	/** @description The canvas document of the Cloud visual builder (JSON text, where the steps are drawn). Leave it out: the stored one stays. */
	// @DataMember
	// @ApiMember(Description="The canvas document of the Cloud visual builder (JSON text, where the steps are drawn). Leave it out: the stored one stays.")
	Canvas *string `json:"canvas,omitempty"`
}

func (SaveCodeWorkflow) CreateResponse() (r WorkflowResponse) { return }
func (SaveCodeWorkflow) HttpMethod() string                   { return "PUT" }

// @Route("/{version}/code/workflows/{Id}/canvas", "PUT")
// @DataContract
type SaveCodeWorkflowCanvas struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
	/** @description The canvas document as JSON text (an object, 64 KB at most). Empty or absent: back to the automatic layout. */
	// @DataMember
	// @ApiMember(Description="The canvas document as JSON text (an object, 64 KB at most). Empty or absent: back to the automatic layout.")
	Canvas *string `json:"canvas,omitempty"`
}

func (SaveCodeWorkflowCanvas) CreateResponse() (r WorkflowResponse) { return }
func (SaveCodeWorkflowCanvas) HttpMethod() string                   { return "PUT" }

// @Route("/{version}/code/workflows/{Id}/start-event", "PUT")
// @DataContract
type SetCodeWorkflowStartEvent struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
	/** @description { source, event, schema? (database), condition? } */
	// @DataMember
	// @ApiMember(Description="{ source, event, schema? (database), condition? }", IsRequired=true)
	Start WorkflowStartEventDto `json:"start"`
}

func (SetCodeWorkflowStartEvent) CreateResponse() (r WorkflowResponse) { return }
func (SetCodeWorkflowStartEvent) HttpMethod() string                   { return "PUT" }

// @Route("/{version}/code/workflows/{Id}/publish", "POST")
// @DataContract
type PublishCodeWorkflow struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
}

func (PublishCodeWorkflow) CreateResponse() (r WorkflowResponse) { return }
func (PublishCodeWorkflow) HttpMethod() string                   { return "POST" }

// @Route("/{version}/code/workflows/{Id}/draft", "GET")
// @DataContract
type GetCodeWorkflowDraft struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
}

func (GetCodeWorkflowDraft) CreateResponse() (r WorkflowResponse) { return }
func (GetCodeWorkflowDraft) HttpMethod() string                   { return "GET" }

// @Route("/{version}/code/workflows/{Id}/draft", "DELETE")
// @DataContract
type DiscardCodeWorkflowDraft struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
}

func (DiscardCodeWorkflowDraft) CreateResponse() (r EmptyResponse) { return }
func (DiscardCodeWorkflowDraft) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/code/workflows/{Id}/versions", "GET")
// @DataContract
type GetCodeWorkflowVersions struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
}

func (GetCodeWorkflowVersions) CreateResponse() (r WorkflowVersionsResponse) { return }
func (GetCodeWorkflowVersions) HttpMethod() string                           { return "GET" }

// @Route("/{version}/code/workflows/{Id}/versions/diff", "GET")
// @DataContract
type GetCodeWorkflowVersionDiff struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
	/** @description The earlier version. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="The earlier version.", IsRequired=true)
	FromVersion int `json:"fromVersion"`
	/** @description The later version. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="The later version.", IsRequired=true)
	ToVersion int `json:"toVersion"`
}

func (GetCodeWorkflowVersionDiff) CreateResponse() (r WorkflowVersionDiffResponse) { return }
func (GetCodeWorkflowVersionDiff) HttpMethod() string                              { return "GET" }

// @Route("/{version}/code/workflows/validate", "POST")
// @DataContract
type ValidateCodeWorkflow struct {
	CodeMashRequestBase
	// @DataMember
	// @ApiMember(IsRequired=true)
	Definition WorkflowDefinitionDto `json:"definition"`
}

func (ValidateCodeWorkflow) CreateResponse() (r ValidateCodeWorkflowResponse) { return }
func (ValidateCodeWorkflow) HttpMethod() string                               { return "POST" }

// @Route("/{version}/code/workflows", "GET")
// @DataContract
type GetCodeWorkflows struct {
	CodeMashListPaginationRequestBase
	/** @description Only enabled (true) or only disabled (false) workflows. */
	// @DataMember
	// @ApiMember(Description="Only enabled (true) or only disabled (false) workflows.")
	IsEnabled *bool `json:"isEnabled,omitempty"`
	/** @description Only workflows whose name contains this text (any case). Empty = every workflow. */
	// @DataMember
	// @ApiMember(Description="Only workflows whose name contains this text (any case). Empty = every workflow.")
	Search *string `json:"search,omitempty"`
}

func (GetCodeWorkflows) CreateResponse() (r WorkflowsResponse) { return }
func (GetCodeWorkflows) HttpMethod() string                    { return "GET" }

// @Route("/{version}/code/workflows/{Id}", "GET")
// @DataContract
type GetCodeWorkflow struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
	/** @description A pinned published version; absent = the latest. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="A pinned published version; absent = the latest.")
	PinnedVersion *int `json:"pinnedVersion,omitempty"`
}

func (GetCodeWorkflow) CreateResponse() (r WorkflowResponse) { return }
func (GetCodeWorkflow) HttpMethod() string                   { return "GET" }

// @Route("/{version}/code/workflows/{Id}", "DELETE")
// @DataContract
type DeleteCodeWorkflow struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
}

func (DeleteCodeWorkflow) CreateResponse() (r EmptyResponse) { return }
func (DeleteCodeWorkflow) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/code/workflows/{Id}/enable", "PUT")
// @DataContract
type EnableCodeWorkflow struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
}

func (EnableCodeWorkflow) CreateResponse() (r WorkflowResponse) { return }
func (EnableCodeWorkflow) HttpMethod() string                   { return "PUT" }

// @Route("/{version}/code/workflows/{Id}/disable", "PUT")
// @DataContract
type DisableCodeWorkflow struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
}

func (DisableCodeWorkflow) CreateResponse() (r WorkflowResponse) { return }
func (DisableCodeWorkflow) HttpMethod() string                   { return "PUT" }

// @Route("/{version}/code/workflows/schema", "GET")
// @DataContract
type GetCodeWorkflowSchema struct {
	CodeMashRequestBase
}

func (GetCodeWorkflowSchema) CreateResponse() (r WorkflowSchemaResponse) { return }
func (GetCodeWorkflowSchema) HttpMethod() string                         { return "GET" }

// @Route("/{version}/code/workflows/enable", "PUT")
// @DataContract
type EnableCodeWorkflows struct {
	CodeMashRequestBase
}

func (EnableCodeWorkflows) CreateResponse() (r EmptyResponse) { return }
func (EnableCodeWorkflows) HttpMethod() string                { return "PUT" }

// @Route("/{version}/code/workflows/disable", "PUT")
// @DataContract
type DisableCodeWorkflows struct {
	CodeMashRequestBase
}

func (DisableCodeWorkflows) CreateResponse() (r EmptyResponse) { return }
func (DisableCodeWorkflows) HttpMethod() string                { return "PUT" }

// @Route("/{version}/code/marketplace/listings/{ListingViewId}/install-workflow", "POST")
// @DataContract
type InstallMarketplaceWorkflow struct {
	CodeMashRequestBase
	/** @description ml_… a listing of kind Workflow. */
	// @DataMember
	// @ApiMember(Description="ml_… a listing of kind Workflow.", IsRequired=true)
	ListingViewId string `json:"listingViewId"`
	/** @description The new workflow's name; absent = the listing's. */
	// @DataMember
	// @ApiMember(Description="The new workflow's name; absent = the listing's.")
	Name *string `json:"name,omitempty"`
	/** @description usr_… the execution identity; absent = the env's default. */
	// @DataMember
	// @ApiMember(Description="usr_… the execution identity; absent = the env's default.")
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	/** @description A value for every reference the listing declares, by key: a collection name, a template id, an integration id. */
	// @DataMember
	// @ApiMember(Description="A value for every reference the listing declares, by key: a collection name, a template id, an integration id.", IsRequired=true)
	References map[string]string `json:"references"`
}

func (InstallMarketplaceWorkflow) CreateResponse() (r WorkflowResponse) { return }
func (InstallMarketplaceWorkflow) HttpMethod() string                   { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/access", "GET")
type GetMarketplaceIntegrationAccess struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (GetMarketplaceIntegrationAccess) CreateResponse() (r GetMarketplaceIntegrationAccessResponse) {
	return
}
func (GetMarketplaceIntegrationAccess) HttpMethod() string { return "GET" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/access/roles", "PUT")
// @DataContract
type SetMarketplaceIntegrationRoleAccess struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @DataMember
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	/** @description The role's composite id: acc_…_nr_… (account / team role) or pr_…_nr_… (project role). */
	// @DataMember
	// @ApiMember(Description="The role's composite id: acc_…_nr_… (account / team role) or pr_…_nr_… (project role).", IsRequired=true)
	RoleId string `json:"roleId"`
	/** @description None, Viewer, FunctionsOnly, ReadOnly or FullAccess. */
	// @DataMember
	// @ApiMember(Description="None, Viewer, FunctionsOnly, ReadOnly or FullAccess.")
	Package MarketplaceAccessLevel `json:"package,omitempty"`
	/** @description True to also give the Manage package (edit the connection, its secrets, validation and functions). */
	// @DataMember
	// @ApiMember(Description="True to also give the Manage package (edit the connection, its secrets, validation and functions).")
	Manage bool `json:"manage,omitempty"`
}

func (SetMarketplaceIntegrationRoleAccess) CreateResponse() (r IdResponse) { return }
func (SetMarketplaceIntegrationRoleAccess) HttpMethod() string             { return "PUT" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/access/roles/custom", "POST")
// @DataContract
type SaveMarketplaceIntegrationCustomAccess struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @DataMember
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	/** @description The role's composite id: acc_…_nr_… or pr_…_nr_…. */
	// @DataMember
	// @ApiMember(Description="The role's composite id: acc_…_nr_… or pr_…_nr_….", IsRequired=true)
	RoleId string `json:"roleId"`
	/** @description The package to start from: None, Viewer, FunctionsOnly, ReadOnly or FullAccess. */
	// @DataMember
	// @ApiMember(Description="The package to start from: None, Viewer, FunctionsOnly, ReadOnly or FullAccess.")
	BasePackage MarketplaceAccessLevel `json:"basePackage,omitempty"`
	/** @description Tool names the role may run (from the connection's tools). */
	// @DataMember
	// @ApiMember(Description="Tool names the role may run (from the connection's tools).")
	Tools []string `json:"tools"`
	/** @description Function ids (func_…) of this connection the role may run. */
	// @DataMember
	// @ApiMember(Description="Function ids (func_…) of this connection the role may run.")
	Functions []string `json:"functions"`
	/** @description True to include the Manage rights (edit the connection, its secrets, validation and functions). */
	// @DataMember
	// @ApiMember(Description="True to include the Manage rights (edit the connection, its secrets, validation and functions).")
	Manage bool `json:"manage,omitempty"`
	/** @description True to write a new policy for this role only when its current custom policy is shared with other roles. */
	// @DataMember
	// @ApiMember(Description="True to write a new policy for this role only when its current custom policy is shared with other roles.")
	NewPolicyForThisRoleOnly bool `json:"newPolicyForThisRoleOnly,omitempty"`
}

func (SaveMarketplaceIntegrationCustomAccess) CreateResponse() (r SaveMarketplaceIntegrationCustomAccessResponse) {
	return
}
func (SaveMarketplaceIntegrationCustomAccess) HttpMethod() string { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/tools", "GET")
type GetMarketplaceIntegrationTools struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (GetMarketplaceIntegrationTools) CreateResponse() (r GetMarketplaceIntegrationToolsResponse) {
	return
}
func (GetMarketplaceIntegrationTools) HttpMethod() string { return "GET" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/oauth/start", "POST")
type StartMarketplaceIntegrationSignIn struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (StartMarketplaceIntegrationSignIn) CreateResponse() (r StartMarketplaceIntegrationSignInResponse) {
	return
}
func (StartMarketplaceIntegrationSignIn) HttpMethod() string { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/oauth/sign-out", "POST")
type SignOutMarketplaceIntegration struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (SignOutMarketplaceIntegration) CreateResponse() (r SignOutMarketplaceIntegrationResponse) {
	return
}
func (SignOutMarketplaceIntegration) HttpMethod() string { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/secrets", "PUT")
// @DataContract
type ReplaceMarketplaceIntegrationSecretsRequest struct {
	CodeMashRequestBase
	/** @description Integration view id (int_…). */
	// @DataMember
	// @ApiMember(Description="Integration view id (int_…).", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	// @DataMember
	Secrets map[string]string `json:"secrets"`
}

func (ReplaceMarketplaceIntegrationSecretsRequest) CreateResponse() (r EmptyMarketplaceSecretsResponse) {
	return
}
func (ReplaceMarketplaceIntegrationSecretsRequest) HttpMethod() string { return "PUT" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/secrets/reveal", "POST")
// @DataContract
type RevealMarketplaceIntegrationSecretsRequest struct {
	CodeMashRequestBase
	/** @description Integration view id (int_…). */
	// @DataMember
	// @ApiMember(Description="Integration view id (int_…).", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (RevealMarketplaceIntegrationSecretsRequest) CreateResponse() (r RevealMarketplaceIntegrationSecretsResponse) {
	return
}
func (RevealMarketplaceIntegrationSecretsRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/token-mappings", "PUT")
// @DataContract
type SetMarketplaceIntegrationTokenMappingsRequest struct {
	CodeMashRequestBase
	/** @description Integration view id (int_…). */
	// @DataMember
	// @ApiMember(Description="Integration view id (int_…).", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
	// @DataMember
	TokenMappings []TokenMappingDto `json:"tokenMappings"`
}

func (SetMarketplaceIntegrationTokenMappingsRequest) CreateResponse() (r SetMarketplaceIntegrationTokenMappingsResponse) {
	return
}
func (SetMarketplaceIntegrationTokenMappingsRequest) HttpMethod() string { return "PUT" }

// @Route("/{version}/code/marketplace/integrations/{IntegrationViewId}/catalog", "GET")
type GetMarketplaceFunctionCatalog struct {
	CodeMashRequestBase
	/** @description Integration view id, from get_marketplace_integrations. */
	// @ApiMember(Description="Integration view id, from get_marketplace_integrations.", IsRequired=true)
	IntegrationViewId string `json:"integrationViewId"`
}

func (GetMarketplaceFunctionCatalog) CreateResponse() (r GetMarketplaceFunctionCatalogResponse) {
	return
}
func (GetMarketplaceFunctionCatalog) HttpMethod() string { return "GET" }

// @Route("/{version}/code/marketplace/functions/runs", "GET")
type GetMarketplaceFunctionRuns struct {
	CodeMashRequestBase
	/** @description The marketplace function whose runs to list, from every source (func_…). One of functionId / triggerId / taskId. */
	// @ApiMember(Description="The marketplace function whose runs to list, from every source (func_…). One of functionId / triggerId / taskId.")
	FunctionId *string `json:"functionId,omitempty"`
	/** @description The trigger whose marketplace function runs to list (trg_…). One of functionId / triggerId / taskId. */
	// @ApiMember(Description="The trigger whose marketplace function runs to list (trg_…). One of functionId / triggerId / taskId.")
	TriggerId *string `json:"triggerId,omitempty"`
	/** @description The scheduler task whose marketplace function runs to list (tsk_…). One of functionId / triggerId / taskId. */
	// @ApiMember(Description="The scheduler task whose marketplace function runs to list (tsk_…). One of functionId / triggerId / taskId.")
	TaskId *string `json:"taskId,omitempty"`
	/** @description The MCP connection whose tool runs to list — the calls an AI chat made to one of its tools without a saved function (int_…). One of functionId / triggerId / taskId / integrationId. */
	// @ApiMember(Description="The MCP connection whose tool runs to list — the calls an AI chat made to one of its tools without a saved function (int_…). One of functionId / triggerId / taskId / integrationId.")
	IntegrationId *string `json:"integrationId,omitempty"`
	/** @description How many runs, newest first: 1-50. Default 20. */
	// @ApiMember(DataType="integer", Description="How many runs, newest first: 1-50. Default 20.")
	Limit *int `json:"limit,omitempty"`
}

func (GetMarketplaceFunctionRuns) CreateResponse() (r GetMarketplaceFunctionRunsResponse) { return }
func (GetMarketplaceFunctionRuns) HttpMethod() string                                     { return "GET" }

// @Route("/{version}/code/functions", "GET")
type GetCodeFunctions struct {
	CodeMashListPaginationRequestBase
	/** @description Code integration id (int_…), from get_code_integrations. */
	// @ApiMember(Description="Code integration id (int_…), from get_code_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
	/** @description Only functions whose id starts with this. */
	// @ApiMember(Description="Only functions whose id starts with this.")
	Prefix *string `json:"prefix,omitempty"`
	/** @description Only functions carrying this tag: "key" or "key=value". */
	// @ApiMember(Description="Only functions carrying this tag: \"key\" or \"key=value\".")
	Tag *string `json:"tag,omitempty"`
}

func (GetCodeFunctions) CreateResponse() (r GetCodeFunctionsResponse) { return }
func (GetCodeFunctions) HttpMethod() string                           { return "GET" }

// @Route("/{version}/code/functions/event-sample", "GET")
type GetCodeFunctionEventSample struct {
	CodeMashRequestBase
	/** @description Database | Membership | Files | Payments | Ai | Scheduler | Manual. */
	// @ApiMember(Description="Database | Membership | Files | Payments | Ai | Scheduler | Manual.", IsRequired=true)
	Source CodeFunctionSource `json:"source"`
	/** @description The event name, e.g. database.record.inserted; omitted = the source's usual one. */
	// @ApiMember(Description="The event name, e.g. database.record.inserted; omitted = the source's usual one.")
	Event *string `json:"event,omitempty"`
	/** @description The schema id to put into data.database.schemaId (Database source). */
	// @ApiMember(Description="The schema id to put into data.database.schemaId (Database source).")
	SchemaId *string `json:"schemaId,omitempty"`
}

func (GetCodeFunctionEventSample) CreateResponse() (r GetCodeFunctionEventSampleResponse) { return }
func (GetCodeFunctionEventSample) HttpMethod() string                                     { return "GET" }

// @Route("/{version}/code/functions/qualifiers", "GET")
type GetCodeFunctionQualifiers struct {
	CodeMashRequestBase
	/** @description Code integration id (int_…), from get_code_integrations. */
	// @ApiMember(Description="Code integration id (int_…), from get_code_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
	/** @description Provider-native function id, from get_code_functions. */
	// @ApiMember(Description="Provider-native function id, from get_code_functions.", IsRequired=true)
	FunctionId string `json:"functionId"`
}

func (GetCodeFunctionQualifiers) CreateResponse() (r GetCodeFunctionQualifiersResponse) { return }
func (GetCodeFunctionQualifiers) HttpMethod() string                                    { return "GET" }

// @Route("/{version}/code/functions/runs", "GET")
type GetCodeFunctionRuns struct {
	CodeMashRequestBase
	/** @description The trigger whose function runs to list (trg_…). One of triggerId / taskId. */
	// @ApiMember(Description="The trigger whose function runs to list (trg_…). One of triggerId / taskId.")
	TriggerId *string `json:"triggerId,omitempty"`
	/** @description The scheduler task whose function runs to list (tsk_…). One of triggerId / taskId. */
	// @ApiMember(Description="The scheduler task whose function runs to list (tsk_…). One of triggerId / taskId.")
	TaskId *string `json:"taskId,omitempty"`
	/** @description The Code integration of the function (int_…). With functionId: every call of that function. */
	// @ApiMember(Description="The Code integration of the function (int_…). With functionId: every call of that function.")
	IntegrationId *string `json:"integrationId,omitempty"`
	/** @description The provider's function id (name or ARN), as GET /code/functions lists it. Needs integrationId. */
	// @ApiMember(Description="The provider's function id (name or ARN), as GET /code/functions lists it. Needs integrationId.")
	FunctionId *string `json:"functionId,omitempty"`
	/** @description How many runs, newest first: 1-50. Default 20. */
	// @ApiMember(DataType="integer", Description="How many runs, newest first: 1-50. Default 20.")
	Limit *int `json:"limit,omitempty"`
}

func (GetCodeFunctionRuns) CreateResponse() (r GetCodeFunctionRunsResponse) { return }
func (GetCodeFunctionRuns) HttpMethod() string                              { return "GET" }

// @Route("/{version}/code/functions/invoke", "POST")
// @DataContract
type InvokeCodeFunction struct {
	CodeMashRequestBase
	/** @description Which function: { integrationId, functionId, qualifier? }. */
	// @DataMember
	// @ApiMember(Description="Which function: { integrationId, functionId, qualifier? }.", IsRequired=true)
	FunctionRef FunctionRefDto `json:"functionRef"`
	// @DataMember
	Payload map[string]interface{} `json:"payload,omitempty"`
	/** @description Sync (wait for the result, default) or Async (fire and forget). */
	// @DataMember
	// @ApiMember(Description="Sync (wait for the result, default) or Async (fire and forget).")
	InvocationType CodeInvocationType `json:"invocationType,omitempty"`
	/** @description The service user the function acts as (usr_…); omitted = you. */
	// @DataMember
	// @ApiMember(Description="The service user the function acts as (usr_…); omitted = you.")
	RunAsUserId *string `json:"runAsUserId,omitempty"`
	/** @description A JSON object → envelope config. No bindings: a manual call has nothing to bind them with. */
	// @DataMember
	// @ApiMember(Description="A JSON object → envelope config. No bindings: a manual call has nothing to bind them with.")
	Config *string `json:"config,omitempty"`
}

func (InvokeCodeFunction) CreateResponse() (r InvokeCodeFunctionResponse) { return }
func (InvokeCodeFunction) HttpMethod() string                             { return "POST" }

// @Route("/{version}/code/workflows/{Id}/invoke", "POST")
// @DataContract
type InvokeCodeWorkflow struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
	/** @description The @Model.Request object; checked against the definition's inputs when it has one. */
	// @DataMember
	// @ApiMember(Description="The @Model.Request object; checked against the definition's inputs when it has one.")
	Payload map[string]interface{} `json:"payload,omitempty"`
	/** @description 0–30 seconds to wait for the run; default 10; 0 answers 202 at once. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="0–30 seconds to wait for the run; default 10; 0 answers 202 at once.")
	WaitSeconds *int `json:"waitSeconds,omitempty"`
	/** @description "draft" to test the draft, a version number to pin one; absent = the latest published. */
	// @DataMember
	// @ApiMember(Description="\"draft\" to test the draft, a version number to pin one; absent = the latest published.")
	RunVersion *string `json:"runVersion,omitempty"`
}

func (InvokeCodeWorkflow) CreateResponse() (r InvokeCodeWorkflowResponse) { return }
func (InvokeCodeWorkflow) HttpMethod() string                             { return "POST" }

// @Route("/{version}/code/workflows/runs", "GET")
// @DataContract
type GetCodeWorkflowWaitingRuns struct {
	CodeMashListPaginationRequestBase
	/** @description running | waiting (default) | succeeded | failed | cancelled */
	// @DataMember
	// @ApiMember(Description="running | waiting (default) | succeeded | failed | cancelled")
	Status *string `json:"status,omitempty"`
	/** @description approval | event | delay | child */
	// @DataMember
	// @ApiMember(Description="approval | event | delay | child")
	WaitingKind *string `json:"waitingKind,omitempty"`
	/** @description "me" or a usr_… id: only approvals assigned to that user. Without code:read only "me" (the default then). */
	// @DataMember
	// @ApiMember(Description="\"me\" or a usr_… id: only approvals assigned to that user. Without code:read only \"me\" (the default then).")
	Assignee *string `json:"assignee,omitempty"`
	/** @description Only runs of this workflow (wf_…). */
	// @DataMember
	// @ApiMember(Description="Only runs of this workflow (wf_…).")
	WorkflowId *string `json:"workflowId,omitempty"`
	/** @description The wait's rendered key, exact match. */
	// @DataMember
	// @ApiMember(Description="The wait's rendered key, exact match.")
	Key *string `json:"key,omitempty"`
}

func (GetCodeWorkflowWaitingRuns) CreateResponse() (r WorkflowRunsResponse) { return }
func (GetCodeWorkflowWaitingRuns) HttpMethod() string                       { return "GET" }

// @Route("/{version}/code/workflows/runs/{RunId}/resume", "POST")
// @DataContract
type ResumeCodeWorkflowRun struct {
	CodeMashRequestBase
	/** @description wfr_… */
	// @DataMember
	// @ApiMember(Description="wfr_…", IsRequired=true)
	RunId string `json:"runId"`
	/** @description Required when several steps wait. */
	// @DataMember
	// @ApiMember(Description="Required when several steps wait.")
	StepId *string `json:"stepId,omitempty"`
	/** @description approved | rejected — required for an approval wait. */
	// @DataMember
	// @ApiMember(Description="approved | rejected — required for an approval wait.")
	Decision *string `json:"decision,omitempty"`
	// @DataMember
	Payload map[string]interface{} `json:"payload,omitempty"`
	/** @description Optional: why — one or two sentences. Kept with the answer and shown on the run (at most 2 000 characters). */
	// @DataMember
	// @ApiMember(Description="Optional: why — one or two sentences. Kept with the answer and shown on the run (at most 2 000 characters).")
	Reason *string `json:"reason,omitempty"`
}

func (ResumeCodeWorkflowRun) CreateResponse() (r WorkflowRunResponse) { return }
func (ResumeCodeWorkflowRun) HttpMethod() string                      { return "POST" }

/** @description What a workflow's one-click link will do — no sign-in, nothing changes. POST the same URL to answer. */
// @Route("/{version}/code/workflows/resume/{Token}", "GET")
// @Api(Description="What a workflow's one-click link will do — no sign-in, nothing changes. POST the same URL to answer.")
// @DataContract
type OpenCodeWorkflowResumeLink struct {
	RequestBase
	/** @description The signed link token from the wait's notification (@Model.Wait.ApproveUrl / RejectUrl / ResumeUrl). */
	// @DataMember
	// @ApiMember(Description="The signed link token from the wait's notification (@Model.Wait.ApproveUrl / RejectUrl / ResumeUrl).", IsRequired=true)
	Token string `json:"token"`
}

func (OpenCodeWorkflowResumeLink) CreateResponse() (r CodeWorkflowResumeLinkResponse) { return }
func (OpenCodeWorkflowResumeLink) HttpMethod() string                                 { return "GET" }

/** @description Answers a workflow's waiting step with a one-click link — no sign-in; the run goes on as the workflow's execution identity. */
// @Route("/{version}/code/workflows/resume/{Token}", "POST")
// @Api(Description="Answers a workflow's waiting step with a one-click link — no sign-in; the run goes on as the workflow's execution identity.")
// @DataContract
type UseCodeWorkflowResumeLink struct {
	RequestBase
	/** @description The signed link token. */
	// @DataMember
	// @ApiMember(Description="The signed link token.", IsRequired=true)
	Token string `json:"token"`
}

func (UseCodeWorkflowResumeLink) CreateResponse() (r WorkflowRunResponse) { return }
func (UseCodeWorkflowResumeLink) HttpMethod() string                      { return "POST" }

// @Route("/{version}/code/workflows/{Id}/runs", "GET")
// @DataContract
type GetCodeWorkflowRuns struct {
	CodeMashListPaginationRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
	/** @description running | waiting | succeeded | failed | cancelled */
	// @DataMember
	// @ApiMember(Description="running | waiting | succeeded | failed | cancelled")
	Status *string `json:"status,omitempty"`
	// @DataMember
	From *time.Time `json:"from,omitempty"`
	// @DataMember
	To *time.Time `json:"to,omitempty"`
	/** @description Only runs of this published workflow version (1, 2, …). Empty = every version. */
	// @DataMember
	// @ApiMember(DataType="integer", Description="Only runs of this published workflow version (1, 2, …). Empty = every version.")
	WorkflowVersion *int `json:"workflowVersion,omitempty"`
}

func (GetCodeWorkflowRuns) CreateResponse() (r WorkflowRunsResponse) { return }
func (GetCodeWorkflowRuns) HttpMethod() string                       { return "GET" }

// @Route("/{version}/code/workflows/runs/{RunId}", "GET")
// @DataContract
type GetCodeWorkflowRun struct {
	CodeMashRequestBase
	/** @description wfr_… */
	// @DataMember
	// @ApiMember(Description="wfr_…", IsRequired=true)
	RunId string `json:"runId"`
}

func (GetCodeWorkflowRun) CreateResponse() (r WorkflowRunResponse) { return }
func (GetCodeWorkflowRun) HttpMethod() string                      { return "GET" }

// @Route("/{version}/code/workflows/runs/{RunId}/logs", "GET")
// @DataContract
type GetCodeWorkflowRunLogs struct {
	CodeMashListPaginationRequestBase
	/** @description wfr_… */
	// @DataMember
	// @ApiMember(Description="wfr_…", IsRequired=true)
	RunId string `json:"runId"`
	/** @description Only this step's lines. */
	// @DataMember
	// @ApiMember(Description="Only this step's lines.")
	StepId *string `json:"stepId,omitempty"`
	/** @description Information | Warning | Error */
	// @DataMember
	// @ApiMember(Description="Information | Warning | Error")
	Level *string `json:"level,omitempty"`
}

func (GetCodeWorkflowRunLogs) CreateResponse() (r WorkflowRunLogsResponse) { return }
func (GetCodeWorkflowRunLogs) HttpMethod() string                          { return "GET" }

// @Route("/{version}/code/workflows/{Id}/resume", "POST")
// @DataContract
type ResumeCodeWorkflowRunByKey struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
	/** @description The wait's rendered key. */
	// @DataMember
	// @ApiMember(Description="The wait's rendered key.", IsRequired=true)
	Key string `json:"key"`
	// @DataMember
	StepId *string `json:"stepId,omitempty"`
	/** @description approved | rejected — required for an approval wait. */
	// @DataMember
	// @ApiMember(Description="approved | rejected — required for an approval wait.")
	Decision *string `json:"decision,omitempty"`
	// @DataMember
	Payload map[string]interface{} `json:"payload,omitempty"`
	/** @description Optional: why — one or two sentences. Kept with the answer and shown on the run (at most 2 000 characters). */
	// @DataMember
	// @ApiMember(Description="Optional: why — one or two sentences. Kept with the answer and shown on the run (at most 2 000 characters).")
	Reason *string `json:"reason,omitempty"`
}

func (ResumeCodeWorkflowRunByKey) CreateResponse() (r WorkflowRunResponse) { return }
func (ResumeCodeWorkflowRunByKey) HttpMethod() string                      { return "POST" }

// @Route("/{version}/code/workflows/runs/{RunId}/retry", "POST")
// @DataContract
type RetryCodeWorkflowRunStep struct {
	CodeMashRequestBase
	/** @description wfr_… */
	// @DataMember
	// @ApiMember(Description="wfr_…", IsRequired=true)
	RunId string `json:"runId"`
	/** @description The failed step; default = the step named in the run's error. */
	// @DataMember
	// @ApiMember(Description="The failed step; default = the step named in the run's error.")
	StepId *string `json:"stepId,omitempty"`
}

func (RetryCodeWorkflowRunStep) CreateResponse() (r WorkflowRunResponse) { return }
func (RetryCodeWorkflowRunStep) HttpMethod() string                      { return "POST" }

// @Route("/{version}/code/workflows/runs/{RunId}/cancel", "POST")
// @DataContract
type CancelCodeWorkflowRun struct {
	CodeMashRequestBase
	/** @description wfr_… */
	// @DataMember
	// @ApiMember(Description="wfr_…", IsRequired=true)
	RunId string `json:"runId"`
	// @DataMember
	Reason *string `json:"reason,omitempty"`
}

func (CancelCodeWorkflowRun) CreateResponse() (r WorkflowRunResponse) { return }
func (CancelCodeWorkflowRun) HttpMethod() string                      { return "POST" }

// @Route("/{version}/code/workflows/{Id}/test", "POST")
// @DataContract
type TestCodeWorkflow struct {
	CodeMashRequestBase
	/** @description wf_… */
	// @DataMember
	// @ApiMember(Description="wf_…", IsRequired=true)
	Id string `json:"id"`
	/** @description database | membership | manual. */
	// @DataMember
	// @ApiMember(Description="database | membership | manual.", IsRequired=true)
	Source string `json:"source"`
	/** @description The event name, e.g. database.record.inserted; absent = inserted (database) or updated (membership). */
	// @DataMember
	// @ApiMember(Description="The event name, e.g. database.record.inserted; absent = inserted (database) or updated (membership).")
	Event *string `json:"event,omitempty"`
	/** @description database: the collection the record is in. */
	// @DataMember
	// @ApiMember(Description="database: the collection the record is in.")
	Collection *string `json:"collection,omitempty"`
	/** @description database: the record's id. */
	// @DataMember
	// @ApiMember(Description="database: the record's id.")
	RecordId *string `json:"recordId,omitempty"`
	/** @description membership: the user's id (usr_…). */
	// @DataMember
	// @ApiMember(Description="membership: the user's id (usr_…).")
	UserId *string `json:"userId,omitempty"`
	/** @description An update only: fields laid over the record or user as its new state (null removes a field). */
	// @DataMember
	// @ApiMember(Description="An update only: fields laid over the record or user as its new state (null removes a field).")
	Edits map[string]interface{} `json:"edits,omitempty"`
	/** @description The @Model.Request object; for a manual test it is checked against the definition's inputs. */
	// @DataMember
	// @ApiMember(Description="The @Model.Request object; for a manual test it is checked against the definition's inputs.")
	Payload map[string]interface{} `json:"payload,omitempty"`
	/** @description "draft" or a version number; absent = the draft when there is one, else the latest published. */
	// @DataMember
	// @ApiMember(Description="\"draft\" or a version number; absent = the draft when there is one, else the latest published.")
	RunVersion *string `json:"runVersion,omitempty"`
}

func (TestCodeWorkflow) CreateResponse() (r InvokeCodeWorkflowResponse) { return }
func (TestCodeWorkflow) HttpMethod() string                             { return "POST" }

/** @description Disable push service */
// @Route("/{version}/notifications/push/disable", "PUT")
// @Api(Description="Disable push service")
type DisablePush struct {
	CodeMashRequestBase
}

func (DisablePush) CreateResponse() (r EmptyResponse) { return }
func (DisablePush) HttpMethod() string                { return "PUT" }

/** @description Lists push disable dependencies */
// @Route("/{version}/notifications/push/disable-dependencies", "GET")
// @Api(Description="Lists push disable dependencies")
type GetPushDisableDependencies struct {
	CodeMashRequestBase
}

func (GetPushDisableDependencies) CreateResponse() (r GetNotificationModuleDisableDependenciesResponse) {
	return
}
func (GetPushDisableDependencies) HttpMethod() string { return "GET" }

/** @description Enable push service */
// @Route("/{version}/notifications/push/enable", "PUT")
// @Api(Description="Enable push service")
type EnablePush struct {
	CodeMashRequestBase
}

func (EnablePush) CreateResponse() (r EmptyResponse) { return }
func (EnablePush) HttpMethod() string                { return "PUT" }

/** @description Archives push template */
// @Route("/{version}/notifications/push/templates/{Id}/archive", "PUT")
// @Api(Description="Archives push template")
type ArchivePushTemplateRequest struct {
	CodeMashRequestBase
	/** @description The push template id to archive. Get it from get_push_templates. */
	// @ApiMember(Description="The push template id to archive. Get it from get_push_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (ArchivePushTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (ArchivePushTemplateRequest) HttpMethod() string                { return "PUT" }

/** @description Clones push template */
// @Route("/{version}/notifications/push/templates/{Id}/clone", "POST")
// @Api(Description="Clones push template")
type ClonePushTemplateRequest struct {
	CodeMashRequestBase
	/** @description The push template id to clone. Get it from get_push_templates. */
	// @ApiMember(Description="The push template id to clone. Get it from get_push_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (ClonePushTemplateRequest) CreateResponse() (r IdResponse) { return }
func (ClonePushTemplateRequest) HttpMethod() string             { return "POST" }

/** @description Create push template */
// @Route("/{version}/notifications/push/templates", "POST")
// @Api(Description="Create push template")
type CreatePushTemplateRequest struct {
	SavePushTemplate
}

func (CreatePushTemplateRequest) CreateResponse() (r IdResponse) { return }
func (CreatePushTemplateRequest) HttpMethod() string             { return "POST" }

/** @description Delete push template */
// @Route("/{version}/notifications/push/templates/{Id}", "DELETE")
// @Api(Description="Delete push template")
type DeletePushTemplateRequest struct {
	CodeMashRequestBase
	/** @description The push template id to delete. Get it from get_push_templates. */
	// @ApiMember(Description="The push template id to delete. Get it from get_push_templates.", IsRequired=true)
	Id string `json:"id"`
}

func (DeletePushTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (DeletePushTemplateRequest) HttpMethod() string                { return "DELETE" }

/** @description Gets a push template */
// @Route("/{version}/notifications/push/templates/{id}", "GET")
// @Api(Description="Gets a push template")
type GetPushTemplate struct {
	CodeMashRequestBase
	/** @description The push template id to fetch. Get it from get_push_templates. */
	// @ApiMember(Description="The push template id to fetch. Get it from get_push_templates.")
	Id string `json:"id"`
}

func (GetPushTemplate) CreateResponse() (r GetPushTemplateResponse) { return }
func (GetPushTemplate) HttpMethod() string                          { return "GET" }

/** @description Gets push templates */
// @Route("/{version}/notifications/push/templates", "GET")
// @Api(Description="Gets push templates")
type GetPushTemplates struct {
	CodeMashListPaginationRequestBase
	/** @description Set true to include archived templates. */
	// @ApiMember(Description="Set true to include archived templates.")
	ShowArchived *bool `json:"showArchived,omitempty"`
	/** @description Optional: return only the template with this id. */
	// @ApiMember(Description="Optional: return only the template with this id.")
	TemplateId *string `json:"templateId,omitempty"`
}

func (GetPushTemplates) CreateResponse() (r GetPushTemplatesResponse) { return }
func (GetPushTemplates) HttpMethod() string                           { return "GET" }

/** @description Gets push template content tokens */
// @Route("/{version}/notifications/push/templates/{id}/tokens", "GET")
// @Api(Description="Gets push template content tokens")
type GetPushMessageContentTokens struct {
	CodeMashRequestBase
	/** @description The push template id to scan for tokens. Get it from get_push_templates. */
	// @ApiMember(Description="The push template id to scan for tokens. Get it from get_push_templates.")
	Id string `json:"id"`
}

func (GetPushMessageContentTokens) CreateResponse() (r GetPushMessageContentTokensResponse) { return }
func (GetPushMessageContentTokens) HttpMethod() string                                      { return "GET" }

/** @description Renders a push template field */
// @Route("/{version}/notifications/push/templates/render", "POST")
// @Api(Description="Renders a push template field")
type RenderPush struct {
	CodeMashRequestBase
	/** @description The Razor template source for the field being rendered (Title, Body, or Subtitle). */
	// @ApiMember(Description="The Razor template source for the field being rendered (Title, Body, or Subtitle).", IsRequired=true)
	Code string `json:"code"`
	/** @description Optional token values already bound for this render pass. */
	// @ApiMember(Description="Optional token values already bound for this render pass.")
	Tokens []TokenMappingDto `json:"tokens,omitempty"`
	/** @description Set true when rendering for a preview (relaxes strict validation). */
	// @ApiMember(Description="Set true when rendering for a preview (relaxes strict validation).")
	IsForPreview bool `json:"isForPreview,omitempty"`
}

func (RenderPush) CreateResponse() (r RenderPushResponse) { return }
func (RenderPush) HttpMethod() string                     { return "POST" }

/** @description Un-archives push template */
// @Route("/{version}/notifications/push/templates/{Id}/unarchive", "PUT")
// @Api(Description="Un-archives push template")
type UnArchivePushTemplateRequest struct {
	CodeMashRequestBase
	/** @description The push template id to unarchive. */
	// @ApiMember(Description="The push template id to unarchive.", IsRequired=true)
	Id string `json:"id"`
}

func (UnArchivePushTemplateRequest) CreateResponse() (r EmptyResponse) { return }
func (UnArchivePushTemplateRequest) HttpMethod() string                { return "PUT" }

/** @description Edit push template */
// @Route("/{version}/notifications/push/templates", "PUT")
// @Api(Description="Edit push template")
type UpdatePushTemplateRequest struct {
	SavePushTemplate
	/** @description The push template id to update. Get it from get_push_templates. */
	// @ApiMember(Description="The push template id to update. Get it from get_push_templates.", IsRequired=true)
	ViewId string `json:"viewId"`
}

func (UpdatePushTemplateRequest) CreateResponse() (r IdResponse) { return }
func (UpdatePushTemplateRequest) HttpMethod() string             { return "PUT" }

/** @description Gets push settings */
// @Route("/{version}/notifications/push/settings", "GET")
// @Api(Description="Gets push settings")
type GetPushSettings struct {
	CodeMashRequestBase
	/** @description The push settings id to fetch. */
	// @ApiMember(Description="The push settings id to fetch.")
	Id string `json:"id"`
}

func (GetPushSettings) CreateResponse() (r GetPushSettingsResponse) { return }
func (GetPushSettings) HttpMethod() string                          { return "GET" }

/** @description Confirm human delivery of a test push */
// @Route("/{version}/notifications/push/integrations/confirm-human-delivery", "POST")
// @Api(Description="Confirm human delivery of a test push")
// @DataContract
type ConfirmPushIntegrationHumanDeliveryRequest struct {
	CodeMashRequestBase
	/** @description The push integration id being verified. Get it from get_push_integrations. */
	// @DataMember
	// @ApiMember(Description="The push integration id being verified. Get it from get_push_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (ConfirmPushIntegrationHumanDeliveryRequest) CreateResponse() (r EmptyResponse) { return }
func (ConfirmPushIntegrationHumanDeliveryRequest) HttpMethod() string                { return "POST" }

/** @description Delete push integration */
// @Route("/{version}/notifications/push/integrations/{Id}", "DELETE")
// @Api(Description="Delete push integration")
type DeletePushIntegrationRequest struct {
	CodeMashRequestBase
	/** @description The push integration id to delete. Get it from get_push_integrations. */
	// @ApiMember(Description="The push integration id to delete. Get it from get_push_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DeletePushIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeletePushIntegrationRequest) HttpMethod() string                { return "DELETE" }

/** @description Disable push integration */
// @Route("/{version}/notifications/push/integrations/{Id}/disable", "PUT")
// @Api(Description="Disable push integration")
type DisablePushIntegrationRequest struct {
	CodeMashRequestBase
	/** @description The push integration id to disable. Get it from get_push_integrations. */
	// @ApiMember(Description="The push integration id to disable. Get it from get_push_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisablePushIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisablePushIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Enable push integration */
// @Route("/{version}/notifications/push/integrations/{Id}/enable", "PUT")
// @Api(Description="Enable push integration")
type EnablePushIntegrationRequest struct {
	CodeMashRequestBase
	/** @description The push integration id to enable. Get it from get_push_integrations. */
	// @ApiMember(Description="The push integration id to enable. Get it from get_push_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnablePushIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnablePushIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Gets a push integration */
// @Route("/{version}/notifications/push/integrations/{id}", "GET")
// @Api(Description="Gets a push integration")
type GetPushIntegration struct {
	CodeMashRequestBase
	/** @description The push integration id to fetch. Get it from get_push_integrations. */
	// @ApiMember(Description="The push integration id to fetch. Get it from get_push_integrations.")
	Id string `json:"id"`
}

func (GetPushIntegration) CreateResponse() (r GetPushIntegrationResponse) { return }
func (GetPushIntegration) HttpMethod() string                             { return "GET" }

/** @description Gets push integrations */
// @Route("/{version}/notifications/push/integrations", "GET")
// @Api(Description="Gets push integrations")
type GetPushIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetPushIntegrations) CreateResponse() (r GetPushIntegrationsResponse) { return }
func (GetPushIntegrations) HttpMethod() string                              { return "GET" }

// @Route("/{version}/notifications/push/integrations", "POST")
// @DataContract
type SavePushIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SavePushIntegration) CreateResponse() (r IdResponse) { return }
func (SavePushIntegration) HttpMethod() string             { return "POST" }

/** @description Sets push integration as default */
// @Route("/{version}/notifications/push/integrations/{Id}/default", "PUT")
// @Api(Description="Sets push integration as default")
type SetPushIntegrationAsDefaultRequest struct {
	CodeMashRequestBase
	/** @description The push integration id to set as default. Get it from get_push_integrations. */
	// @ApiMember(Description="The push integration id to set as default. Get it from get_push_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (SetPushIntegrationAsDefaultRequest) CreateResponse() (r EmptyResponse) { return }
func (SetPushIntegrationAsDefaultRequest) HttpMethod() string                { return "PUT" }

/** @description Test push integration */
// @Route("/{version}/notifications/push/integrations/test", "POST")
// @Api(Description="Test push integration")
type TestPushIntegration struct {
	CodeMashRequestBase
	/** @description The push integration id to test. Get it from get_push_integrations. */
	// @DataMember
	// @ApiMember(Description="The push integration id to test. Get it from get_push_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
	/** @description The device token the test is sent to — a device registered for the person receiving the test (get it from get_push_devices). Required for every real provider, except that Firebase without one checks the connection and sends nothing (the Sandbox integration also tests without one). For a web device it is the browser subscription JSON. Requires DeliveryFamily. */
	// @DataMember
	// @ApiMember(Description="The device token the test is sent to — a device registered for the person receiving the test (get it from get_push_devices). Required for every real provider, except that Firebase without one checks the connection and sends nothing (the Sandbox integration also tests without one). For a web device it is the browser subscription JSON. Requires DeliveryFamily.")
	TestToken *string `json:"testToken,omitempty"`
	/** @description The delivery family of TestToken: ios, android, chrome (any browser web push) or safari. Requires TestToken. */
	// @DataMember
	// @ApiMember(Description="The delivery family of TestToken: ios, android, chrome (any browser web push) or safari. Requires TestToken.")
	DeliveryFamily *string `json:"deliveryFamily,omitempty"`
}

func (TestPushIntegration) CreateResponse() (r TestEmailIntegrationResponse) { return }
func (TestPushIntegration) HttpMethod() string                               { return "POST" }

/** @description Registers a device for push notifications */
// @Route("/{version}/notifications/push/devices", "POST")
// @Api(Description="Registers a device for push notifications")
// @DataContract
type RegisterDevice struct {
	RequestBase
	/** @description The device details: OS, token, model, and delivery family. */
	// @DataMember
	// @ApiMember(Description="The device details: OS, token, model, and delivery family.", IsRequired=true)
	PushDeviceDto PushDeviceDto `json:"pushDeviceDto"`
	/** @description The id of the user this device belongs to. */
	// @DataMember
	// @ApiMember(Description="The id of the user this device belongs to.", IsRequired=true)
	UserId string `json:"userId"`
	// @DataMember
	ProjectId string `json:"projectId"`
	/** @description Optional account id to associate with the device. */
	// @DataMember
	// @ApiMember(Description="Optional account id to associate with the device.")
	AccountId *string `json:"accountId,omitempty"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (RegisterDevice) CreateResponse() (r IdResponse) { return }
func (RegisterDevice) HttpMethod() string             { return "POST" }

/** @description Deletes a registered push device */
// @Route("/{version}/notifications/push/devices/{Id}", "DELETE")
// @Api(Description="Deletes a registered push device")
type DeletePushDevice struct {
	CodeMashRequestBase
	/** @description The device id (pnd_…) to delete. Get it from get_push_devices. */
	// @ApiMember(Description="The device id (pnd_…) to delete. Get it from get_push_devices.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional database integration id; omit to use the project's default for the environment. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default for the environment.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (DeletePushDevice) CreateResponse() (r EmptyResponse) { return }
func (DeletePushDevice) HttpMethod() string                { return "DELETE" }

/** @description Gets a registered push device */
// @Route("/{version}/notifications/push/devices/{id}", "GET")
// @Api(Description="Gets a registered push device")
type GetPushDevice struct {
	CodeMashRequestBase
	/** @description The device id to fetch. Get it from get_push_devices. */
	// @ApiMember(Description="The device id to fetch. Get it from get_push_devices.")
	Id string `json:"id"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetPushDevice) CreateResponse() (r GetPushDeviceResponse) { return }
func (GetPushDevice) HttpMethod() string                        { return "GET" }

/** @description Gets registered push devices */
// @Route("/{version}/notifications/push/devices", "GET")
// @Api(Description="Gets registered push devices")
type GetPushDevices struct {
	CodeMashListPaginationRequestBase
	/** @description Optional: only the devices of this user. */
	// @ApiMember(Description="Optional: only the devices of this user.")
	UserId *string `json:"userId,omitempty"`
	/** @description Optional: only the device registered with this provider token. */
	// @ApiMember(Description="Optional: only the device registered with this provider token.")
	DeviceKey *string `json:"deviceKey,omitempty"`
	/** @description Optional: only devices of this platform — ios, android, chrome or safari. */
	// @ApiMember(Description="Optional: only devices of this platform — ios, android, chrome or safari.")
	Platform *string `json:"platform,omitempty"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional push integration id: only the devices this integration can send to — its platform (Apple APNs → iOS, Firebase → Android …) and its kind of token. The Fake integration takes every device. */
	// @ApiMember(Description="Optional push integration id: only the devices this integration can send to — its platform (Apple APNs → iOS, Firebase → Android …) and its kind of token. The Fake integration takes every device.")
	IntegrationId *string `json:"integrationId,omitempty"`
}

func (GetPushDevices) CreateResponse() (r GetPushDevicesResponse) { return }
func (GetPushDevices) HttpMethod() string                         { return "GET" }

// @Route("/{version}/notifications/inbox", "GET")
type GetNotificationInboxRequest struct {
	CodeMashListPaginationRequestBase
	UnreadOnly bool    `json:"unreadOnly,omitempty"`
	Channel    *string `json:"channel,omitempty"`
}

func (GetNotificationInboxRequest) CreateResponse() (r GetNotificationInboxResponse) { return }
func (GetNotificationInboxRequest) HttpMethod() string                               { return "GET" }

// @Route("/{version}/notifications/inbox/unread-count", "GET")
type GetUnreadCountRequest struct {
	CodeMashRequestBase
}

func (GetUnreadCountRequest) CreateResponse() (r GetUnreadCountResponse) { return }
func (GetUnreadCountRequest) HttpMethod() string                         { return "GET" }

// @Route("/{version}/notifications/inbox/{notificationId}/read", "POST")
type MarkNotificationReadRequest struct {
	CodeMashRequestBase
	NotificationId string `json:"notificationId"`
}

func (MarkNotificationReadRequest) CreateResponse() (r MarkNotificationReadResponse) { return }
func (MarkNotificationReadRequest) HttpMethod() string                               { return "POST" }

// @Route("/{version}/notifications/inbox/read-all", "POST")
type MarkAllNotificationsReadRequest struct {
	CodeMashRequestBase
}

func (MarkAllNotificationsReadRequest) CreateResponse() (r MarkAllNotificationsReadResponse) { return }
func (MarkAllNotificationsReadRequest) HttpMethod() string                                   { return "POST" }

/** @description Disable payments service */
// @Route("/{version}/payments/disable", "PUT")
// @Api(Description="Disable payments service")
type DisablePayments struct {
	CodeMashRequestBase
}

func (DisablePayments) CreateResponse() (r EmptyResponse) { return }
func (DisablePayments) HttpMethod() string                { return "PUT" }

/** @description Enable payments service */
// @Route("/{version}/payments/enable", "PUT")
// @Api(Description="Enable payments service")
type EnablePayments struct {
	CodeMashRequestBase
}

func (EnablePayments) CreateResponse() (r EmptyResponse) { return }
func (EnablePayments) HttpMethod() string                { return "PUT" }

/** @description Gets the received payment webhooks log */
// @Route("/{version}/payments/webhooks/log", "GET")
// @Api(Description="Gets the received payment webhooks log")
type GetPaymentsWebhookLog struct {
	CodeMashRequestBase
	/** @description Only rows for this payments integration (view id). Omit for the whole project. */
	// @ApiMember(DataType="string", Description="Only rows for this payments integration (view id). Omit for the whole project.")
	IntegrationId *string `json:"integrationId,omitempty"`
	/** @description Max rows to return, newest first. Default 50, ceiling 200. */
	// @ApiMember(DataType="int", Description="Max rows to return, newest first. Default 50, ceiling 200.")
	Limit *int `json:"limit,omitempty"`
}

func (GetPaymentsWebhookLog) CreateResponse() (r GetPaymentsWebhookLogResponse) { return }
func (GetPaymentsWebhookLog) HttpMethod() string                                { return "GET" }

/** @description Lists the received payment webhooks of the request's environment, newest first */
// @Route("/{version}/payments/webhooks/runs", "GET")
// @Api(Description="Lists the received payment webhooks of the request's environment, newest first")
type GetPaymentsWebhookRuns struct {
	CodeMashListPaginationRequestBase
	/** @description Only events posted to this payments integration (int_…). */
	// @ApiMember(Description="Only events posted to this payments integration (int_…).")
	IntegrationId *string `json:"integrationId,omitempty"`
	/** @description Only this provider event name (e.g. payment_intent.succeeded, payment.success). */
	// @ApiMember(Description="Only this provider event name (e.g. payment_intent.succeeded, payment.success).")
	EventName *string `json:"eventName,omitempty"`
	/** @description Only events that reached this trigger (trg_…). */
	// @ApiMember(Description="Only events that reached this trigger (trg_…).")
	TriggerId *string `json:"triggerId,omitempty"`
	/** @description applied (processed) · ignored (200, e.g. duplicate) · refused (4xx) · failed (5xx) · all (default). */
	// @ApiMember(Description="applied (processed) · ignored (200, e.g. duplicate) · refused (4xx) · failed (5xx) · all (default).")
	Outcome *string `json:"outcome,omitempty"`
	/** @description Received at or after this UTC time. */
	// @ApiMember(DataType="string", Description="Received at or after this UTC time.", Format="date-time")
	FromUtc *time.Time `json:"fromUtc,omitempty"`
	/** @description Received at or before this UTC time. */
	// @ApiMember(DataType="string", Description="Received at or before this UTC time.", Format="date-time")
	ToUtc *time.Time `json:"toUtc,omitempty"`
}

func (GetPaymentsWebhookRuns) CreateResponse() (r GetPaymentsWebhookRunsResponse) { return }
func (GetPaymentsWebhookRuns) HttpMethod() string                                 { return "GET" }

/** @description Reads one received payment webhook with its masked raw call */
// @Route("/{version}/payments/webhooks/runs/{Id}", "GET")
// @Api(Description="Reads one received payment webhook with its masked raw call")
type GetPaymentsWebhookRun struct {
	CodeMashRequestBase
	/** @description The run id (pwr_…). */
	// @ApiMember(Description="The run id (pwr_…).", IsRequired=true)
	Id string `json:"id"`
}

func (GetPaymentsWebhookRun) CreateResponse() (r GetPaymentsWebhookRunResponse) { return }
func (GetPaymentsWebhookRun) HttpMethod() string                                { return "GET" }

/** @description Delete payments trigger */
// @Route("/{version}/payments/triggers/{triggerId}", "DELETE")
// @Api(Description="Delete payments trigger")
// @DataContract
type DeletePaymentsTrigger struct {
	DeleteTrigger
}

func (DeletePaymentsTrigger) CreateResponse() (r EmptyResponse) { return }
func (DeletePaymentsTrigger) HttpMethod() string                { return "DELETE" }

/** @description Disable payments trigger */
// @Route("/{version}/payments/triggers/{triggerId}/disable", "PATCH")
// @Api(Description="Disable payments trigger")
// @DataContract
type DisablePaymentsTrigger struct {
	DisableTrigger
}

func (DisablePaymentsTrigger) CreateResponse() (r EmptyResponse) { return }
func (DisablePaymentsTrigger) HttpMethod() string                { return "PATCH" }

/** @description Enable payments trigger */
// @Route("/{version}/payments/triggers/{triggerId}/enable", "PATCH")
// @Api(Description="Enable payments trigger")
// @DataContract
type EnablePaymentsTrigger struct {
	EnableTrigger
}

func (EnablePaymentsTrigger) CreateResponse() (r EmptyResponse) { return }
func (EnablePaymentsTrigger) HttpMethod() string                { return "PATCH" }

/** @description Gets payments trigger by specified Id */
// @Route("/{version}/payments/triggers/{id}", "GET")
// @Api(Description="Gets payments trigger by specified Id")
type GetPaymentsTrigger struct {
	GetTrigger
}

func (GetPaymentsTrigger) CreateResponse() (r GetPaymentsTriggerResponse) { return }
func (GetPaymentsTrigger) HttpMethod() string                             { return "GET" }

/** @description Gets payments triggers */
// @Route("/{version}/payments/triggers", "GET")
// @Api(Description="Gets payments triggers")
type GetPaymentsTriggers struct {
	GetTriggers
}

func (GetPaymentsTriggers) CreateResponse() (r GetPaymentsTriggersResponse) { return }
func (GetPaymentsTriggers) HttpMethod() string                              { return "GET" }

// @Route("/{version}/payments/triggers", "POST")
// @DataContract
type SavePaymentsTrigger struct {
	SaveTrigger
}

func (SavePaymentsTrigger) CreateResponse() (r IdResponse) { return }
func (SavePaymentsTrigger) HttpMethod() string             { return "POST" }

/** @description Confirm that you received or verified the test payment integration outcome. */
// @Route("/{version}/payments/integrations/confirm-human-delivery", "POST")
// @Api(Description="Confirm that you received or verified the test payment integration outcome.")
// @DataContract
type ConfirmPaymentsIntegrationHumanDeliveryRequest struct {
	CodeMashRequestBase
	/** @description The id of the payments integration whose test outcome is being confirmed. */
	// @DataMember
	// @ApiMember(Description="The id of the payments integration whose test outcome is being confirmed.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (ConfirmPaymentsIntegrationHumanDeliveryRequest) CreateResponse() (r EmptyResponse) { return }
func (ConfirmPaymentsIntegrationHumanDeliveryRequest) HttpMethod() string                { return "POST" }

/** @description Delete integration for particular project */
// @Route("/{version}/payments/integrations/{Id}", "DELETE")
// @Api(Description="Delete integration for particular project")
type DeletePaymentsIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Payments integration id to delete, from get_payments_integrations. */
	// @ApiMember(Description="Payments integration id to delete, from get_payments_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DeletePaymentsIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeletePaymentsIntegrationRequest) HttpMethod() string                { return "DELETE" }

/** @description Disable integration for particular project */
// @Route("/{version}/payments/integrations/{Id}/disable", "PUT")
// @Api(Description="Disable integration for particular project")
type DisablePaymentsIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Payments integration id to disable, from get_payments_integrations. */
	// @ApiMember(Description="Payments integration id to disable, from get_payments_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisablePaymentsIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisablePaymentsIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Enable integration for particular project */
// @Route("/{version}/payments/integrations/{Id}/enable", "PUT")
// @Api(Description="Enable integration for particular project")
type EnablePaymentsIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Payments integration id to enable, from get_payments_integrations. */
	// @ApiMember(Description="Payments integration id to enable, from get_payments_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnablePaymentsIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnablePaymentsIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Gets integration by specified Id */
// @Route("/{version}/payments/integrations/{id}", "GET")
// @Api(Description="Gets integration by specified Id")
type GetPaymentsIntegration struct {
	CodeMashRequestBase
	/** @description Payments integration id to fetch, from get_payments_integrations. */
	// @ApiMember(Description="Payments integration id to fetch, from get_payments_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (GetPaymentsIntegration) CreateResponse() (r GetPaymentsIntegrationResponse) { return }
func (GetPaymentsIntegration) HttpMethod() string                                 { return "GET" }

/** @description Gets integrations */
// @Route("/{version}/payments/integrations", "GET")
// @Api(Description="Gets integrations")
type GetPaymentsIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetPaymentsIntegrations) CreateResponse() (r GetPaymentsIntegrationsResponse) { return }
func (GetPaymentsIntegrations) HttpMethod() string                                  { return "GET" }

/** @description Saves payments integration */
// @Route("/{version}/payments/integrations", "POST")
// @Api(Description="Saves payments integration")
// @DataContract
type SavePaymentsIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SavePaymentsIntegration) CreateResponse() (r IdResponse) { return }
func (SavePaymentsIntegration) HttpMethod() string             { return "POST" }

/** @description Test payments integration */
// @Route("/{version}/payments/integrations/test", "POST")
// @Api(Description="Test payments integration")
type TestPaymentsIntegration struct {
	CodeMashRequestBase
	/** @description The id of the payments integration to test. */
	// @ApiMember(Description="The id of the payments integration to test.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (TestPaymentsIntegration) CreateResponse() (r TestPaymentsIntegrationResponse) { return }
func (TestPaymentsIntegration) HttpMethod() string                                  { return "POST" }

/** @description Opens a 0.01 test payment at the provider of a payments integration and returns the link to pay it. */
// @Route("/{version}/payments/integrations/test-payment", "POST")
// @Api(Description="Opens a 0.01 test payment at the provider of a payments integration and returns the link to pay it.")
// @DataContract
type StartPaymentsIntegrationTestPaymentRequest struct {
	CodeMashRequestBase
	/** @description The id of the payments integration to test with a real payment. */
	// @DataMember
	// @ApiMember(Description="The id of the payments integration to test with a real payment.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
	/** @description Where the provider sends the payer back after paying: an absolute https URL (http only for localhost). */
	// @DataMember
	// @ApiMember(Description="Where the provider sends the payer back after paying: an absolute https URL (http only for localhost).", IsRequired=true)
	ReturnUrl string `json:"returnUrl"`
}

func (StartPaymentsIntegrationTestPaymentRequest) CreateResponse() (r StartPaymentsIntegrationTestPaymentResponse) {
	return
}
func (StartPaymentsIntegrationTestPaymentRequest) HttpMethod() string { return "POST" }

/** @description Disable logging service */
// @Route("/{version}/logs/disable", "PUT")
// @Api(Description="Disable logging service")
type DisableLogging struct {
	CodeMashRequestBase
}

func (DisableLogging) CreateResponse() (r EmptyResponse) { return }
func (DisableLogging) HttpMethod() string                { return "PUT" }

// @Route("/{version}/logs/enable", "PUT")
type EnableLogging struct {
	CodeMashRequestBase
	/** @description When true, also create a Norbix Logging integration backed by the project's default database. */
	// @ApiMember(DataType="boolean", Description="When true, also create a Norbix Logging integration backed by the project's default database.", Name="createNorbixLogging", ParameterType="query")
	CreateNorbixLogging bool `json:"createNorbixLogging,omitempty"`
}

func (EnableLogging) CreateResponse() (r EmptyResponse) { return }
func (EnableLogging) HttpMethod() string                { return "PUT" }

/** @description Delete integration for particular project */
// @Route("/{version}/logs/integrations/{Id}", "DELETE")
// @Api(Description="Delete integration for particular project")
type DeleteLoggingIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Logging integration id to delete, from get_logging_integrations. */
	// @ApiMember(Description="Logging integration id to delete, from get_logging_integrations.", IsRequired=true)
	Id string `json:"id"`
	/** @description When true and this is a Norbix Logging integration, also permanently wipes the stored log entries in its backing database. Ignored for other providers. */
	// @ApiMember(Description="When true and this is a Norbix Logging integration, also permanently wipes the stored log entries in its backing database. Ignored for other providers.")
	WipeLogs bool `json:"wipeLogs,omitempty"`
}

func (DeleteLoggingIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteLoggingIntegrationRequest) HttpMethod() string                { return "DELETE" }

/** @description Disable integration for particular project */
// @Route("/{version}/logs/integrations/{Id}/disable", "PUT")
// @Api(Description="Disable integration for particular project")
type DisableLoggingIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Logging integration id to disable, from get_logging_integrations. */
	// @ApiMember(Description="Logging integration id to disable, from get_logging_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (DisableLoggingIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableLoggingIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Enable integration for particular project */
// @Route("/{version}/logs/integrations/{Id}/enable", "PUT")
// @Api(Description="Enable integration for particular project")
type EnableLoggingIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Logging integration id to enable, from get_logging_integrations. */
	// @ApiMember(Description="Logging integration id to enable, from get_logging_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (EnableLoggingIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableLoggingIntegrationRequest) HttpMethod() string                { return "PUT" }

/** @description Gets integration by specified Id */
// @Route("/{version}/logs/integrations/{id}", "GET")
// @Api(Description="Gets integration by specified Id")
type GetLoggingIntegration struct {
	CodeMashRequestBase
	/** @description Logging integration id to fetch, from get_logging_integrations. */
	// @ApiMember(Description="Logging integration id to fetch, from get_logging_integrations.", IsRequired=true)
	Id string `json:"id"`
}

func (GetLoggingIntegration) CreateResponse() (r GetLoggingIntegrationResponse) { return }
func (GetLoggingIntegration) HttpMethod() string                                { return "GET" }

/** @description Gets integrations */
// @Route("/{version}/logs/integrations", "GET")
// @Api(Description="Gets integrations")
type GetLoggingIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetLoggingIntegrations) CreateResponse() (r GetLoggingIntegrationsResponse) { return }
func (GetLoggingIntegrations) HttpMethod() string                                 { return "GET" }

/** @description Saves logging integration */
// @Route("/{version}/logs/integrations", "POST")
// @Api(Description="Saves logging integration")
// @DataContract
type SaveLoggingIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveLoggingIntegration) CreateResponse() (r IdResponse) { return }
func (SaveLoggingIntegration) HttpMethod() string             { return "POST" }

/** @description Test logging integration */
// @Route("/{version}/logs/integrations/test", "POST")
// @Api(Description="Test logging integration")
type TestLoggingIntegration struct {
	CodeMashRequestBase
	/** @description Logging integration id to test, from get_logging_integrations. */
	// @ApiMember(Description="Logging integration id to test, from get_logging_integrations.", IsRequired=true)
	IntegrationId string `json:"integrationId"`
}

func (TestLoggingIntegration) CreateResponse() (r TestLoggingIntegrationResponse) { return }
func (TestLoggingIntegration) HttpMethod() string                                 { return "POST" }

/** @description Delete every log entry stored in the project's Norbix Logging integration */
// @Route("/{version}/logs/clean", "POST")
// @Api(Description="Delete every log entry stored in the project's Norbix Logging integration")
type CleanLogs struct {
	CodeMashRequestBase
}

func (CleanLogs) CreateResponse() (r CleanLogsResponse) { return }
func (CleanLogs) HttpMethod() string                    { return "POST" }

/** @description Fetch the audit trail for a correlation id */
// @Route("/{version}/logs/audit", "GET")
// @Api(Description="Fetch the audit trail for a correlation id")
type GetLogsByCorrelationId struct {
	CodeMashRequestBase
	/** @description The correlation id whose full request trail you want. */
	// @ApiMember(DataType="string", Description="The correlation id whose full request trail you want.", IsRequired=true, Name="correlationId", ParameterType="query")
	TargetCorrelationId string `json:"targetCorrelationId"`
}

func (GetLogsByCorrelationId) CreateResponse() (r GetLogsByCorrelationIdResponse) { return }
func (GetLogsByCorrelationId) HttpMethod() string                                 { return "GET" }

/** @description Fetch one tenant log entry by id */
// @Route("/{version}/logs/{Id}", "GET")
// @Api(Description="Fetch one tenant log entry by id")
type GetLog struct {
	CodeMashRequestBase
	/** @description The log entry id (24 hex characters), from a get_logs row. */
	// @ApiMember(Description="The log entry id (24 hex characters), from a get_logs row.", IsRequired=true)
	Id string `json:"id"`
}

func (GetLog) CreateResponse() (r GetLogResponse) { return }
func (GetLog) HttpMethod() string                 { return "GET" }

/** @description Fetch a filtered, cursor-paged list of tenant log entries */
// @Route("/{version}/logs", "GET")
// @Api(Description="Fetch a filtered, cursor-paged list of tenant log entries")
type GetLogs struct {
	CodeMashListPaginationRequestBase
	/** @description Severity filter: Information, Warning or Error. */
	// @ApiMember(DataType="string", Description="Severity filter: Information, Warning or Error.", Name="level", ParameterType="query")
	Level *string `json:"level,omitempty"`
	/** @description Module filter: Database, Email, Membership, etc. */
	// @ApiMember(DataType="string", Description="Module filter: Database, Email, Membership, etc.", Name="module", ParameterType="query")
	Module *string `json:"module,omitempty"`
	/** @description Correlation id filter. Empty = no filter (show all). */
	// @ApiMember(DataType="string", Description="Correlation id filter. Empty = no filter (show all).", Name="logCorrelationId", ParameterType="query")
	LogCorrelationId *string `json:"logCorrelationId,omitempty"`
	/** @description Exact event code filter (e.g. db:record:insert). */
	// @ApiMember(DataType="string", Description="Exact event code filter (e.g. db:record:insert).", Name="eventCode", ParameterType="query")
	EventCode *string `json:"eventCode,omitempty"`
	/** @description Free-text search over title and message. */
	// @ApiMember(DataType="string", Description="Free-text search over title and message.", Name="search", ParameterType="query")
	Search *string `json:"search,omitempty"`
	/** @description Meta key to filter on (e.g. taskId). Letters, digits and _ only. Must come with metaValue. */
	// @ApiMember(DataType="string", Description="Meta key to filter on (e.g. taskId). Letters, digits and _ only. Must come with metaValue.", Name="metaKey", ParameterType="query")
	MetaKey *string `json:"metaKey,omitempty"`
	/** @description Exact Meta value for metaKey (e.g. a task id tsk_...). Must come with metaKey. */
	// @ApiMember(DataType="string", Description="Exact Meta value for metaKey (e.g. a task id tsk_...). Must come with metaKey.", Name="metaValue", ParameterType="query")
	MetaValue *string `json:"metaValue,omitempty"`
	/** @description Start of the timestamp range (inclusive, UTC). Optional. */
	// @ApiMember(Description="Start of the timestamp range (inclusive, UTC). Optional.")
	FromUtc *time.Time `json:"fromUtc,omitempty"`
	/** @description End of the timestamp range (inclusive, UTC). Optional. */
	// @ApiMember(Description="End of the timestamp range (inclusive, UTC). Optional.")
	ToUtc *time.Time `json:"toUtc,omitempty"`
}

func (GetLogs) CreateResponse() (r GetLogsResponse) { return }
func (GetLogs) HttpMethod() string                  { return "GET" }

/** @description Fetch the per-project log settings (flags) */
// @Route("/{version}/logs/settings", "GET")
// @Api(Description="Fetch the per-project log settings (flags)")
type GetLogSettings struct {
	CodeMashRequestBase
}

func (GetLogSettings) CreateResponse() (r GetLogSettingsResponse) { return }
func (GetLogSettings) HttpMethod() string                         { return "GET" }

/** @description Update the per-project log settings (flags) */
// @Route("/{version}/logs/settings", "POST")
// @Api(Description="Update the per-project log settings (flags)")
type SaveLogSettings struct {
	CodeMashRequestBase
	/** @description Drop log entries from requests originating from the Norbix studio (cloud dashboard). Not sent = unchanged. */
	// @ApiMember(Description="Drop log entries from requests originating from the Norbix studio (cloud dashboard). Not sent = unchanged.")
	SkipCloudDashboardLogs *bool `json:"skipCloudDashboardLogs,omitempty"`
	/** @description Strip request/response body meta off http:request / http:response log entries. Not sent = unchanged. */
	// @ApiMember(Description="Strip request/response body meta off http:request / http:response log entries. Not sent = unchanged.")
	SkipHttpBodyMeta *bool `json:"skipHttpBodyMeta,omitempty"`
	/** @description Turn on tenant-visible log entries for AI chat turns. Default false. Not sent = unchanged. */
	// @ApiMember(Description="Turn on tenant-visible log entries for AI chat turns. Default false. Not sent = unchanged.")
	AiChatLoggingEnabled *bool `json:"aiChatLoggingEnabled,omitempty"`
}

func (SaveLogSettings) CreateResponse() (r SaveLogSettingsResponse) { return }
func (SaveLogSettings) HttpMethod() string                          { return "POST" }

/** @description Paste-ready prompt and client snippets to connect an AI tool to this installation. */
// @Route("/{version}/account/agent/onboarding", "GET")
// @Api(Description="Paste-ready prompt and client snippets to connect an AI tool to this installation.")
type GetAgentOnboardingRequest struct {
	RequestBase
	ProjectId *string `json:"projectId,omitempty"`
}

func (GetAgentOnboardingRequest) CreateResponse() (r GetAgentOnboardingResponse) { return }
func (GetAgentOnboardingRequest) HttpMethod() string                             { return "GET" }

/** @description The AI project-context summary: the projects the caller may work on, with their settings — never a secret. */
// @Route("/{version}/account/ai/context", "GET")
// @Api(Description="The AI project-context summary: the projects the caller may work on, with their settings — never a secret.")
type GetAiContextRequest struct {
	RequestBase
	ProjectId    *string `json:"projectId,omitempty"`
	Format       *string `json:"format,omitempty"`
	KnownVersion *string `json:"knownVersion,omitempty"`
}

func (GetAiContextRequest) CreateResponse() (r GetAiContextResponse) { return }
func (GetAiContextRequest) HttpMethod() string                       { return "GET" }

/** @description Lists the AI tools this host exposes (external-agent bridge). */
// @Route("/{version}/account/ai/tools", "GET")
// @Api(Description="Lists the AI tools this host exposes (external-agent bridge).")
type GetAiToolsRequest struct {
	RequestBase
	Toolset *string `json:"toolset,omitempty"`
}

func (GetAiToolsRequest) CreateResponse() (r GetAiToolsResponse) { return }
func (GetAiToolsRequest) HttpMethod() string                     { return "GET" }

/** @description Invokes one AI tool directly (external-agent bridge). */
// @Route("/{version}/account/ai/tools/{ToolName}", "POST")
// @Api(Description="Invokes one AI tool directly (external-agent bridge).")
type InvokeAiToolRequest struct {
	RequestBase
	ToolName      string  `json:"toolName"`
	ArgumentsJson *string `json:"argumentsJson,omitempty"`
}

func (InvokeAiToolRequest) CreateResponse() (r InvokeAiToolResponse) { return }
func (InvokeAiToolRequest) HttpMethod() string                       { return "POST" }

/** @description Plans (preview) or builds (apply) a whole project from one spec. */
// @Route("/{version}/account/ai/scaffold", "POST")
// @Api(Description="Plans (preview) or builds (apply) a whole project from one spec.")
type ScaffoldProjectRequest struct {
	RequestBase
	/** @description The project spec (a JSON object) — see the tool description. */
	// @ApiMember(Description="The project spec (a JSON object) — see the tool description.", IsRequired=true)
	Spec string `json:"spec"`
	/** @description 'preview' (writes nothing) or 'apply' (builds the project). */
	// @ApiMember(Description="'preview' (writes nothing) or 'apply' (builds the project).", IsRequired=true)
	Mode string  `json:"mode"`
	Env  *string `json:"env,omitempty"`
}

func (ScaffoldProjectRequest) CreateResponse() (r ScaffoldProjectResponse) { return }
func (ScaffoldProjectRequest) HttpMethod() string                          { return "POST" }

/** @description Validates a collection schema without saving it. */
// @Route("/{version}/account/ai/schemas/validate", "POST")
// @Api(Description="Validates a collection schema without saving it.")
type ValidateSchemaRequest struct {
	RequestBase
	/** @description The schema as JSON — see the tool description. */
	// @ApiMember(Description="The schema as JSON — see the tool description.", IsRequired=true)
	SchemaJson string `json:"schemaJson"`
}

func (ValidateSchemaRequest) CreateResponse() (r ValidateSchemaResponse) { return }
func (ValidateSchemaRequest) HttpMethod() string                         { return "POST" }

/** @description Renders an email, push or SMS template with sample data. */
// @Route("/{version}/account/ai/templates/render-preview", "POST")
// @Api(Description="Renders an email, push or SMS template with sample data.")
type RenderTemplatePreviewRequest struct {
	RequestBase
	/** @description The project of templateId. Not needed to render a body. */
	// @ApiMember(Description="The project of templateId. Not needed to render a body.")
	ProjectId string  `json:"projectId"`
	Env       *string `json:"env,omitempty"`
	/** @description email | push | sms */
	// @ApiMember(Description="email | push | sms", IsRequired=true)
	Channel string `json:"channel"`
	/** @description An existing template id (tmpl_…). Needs projectId. Leave empty to render body instead. */
	// @ApiMember(Description="An existing template id (tmpl_…). Needs projectId. Leave empty to render body instead.")
	TemplateId *string `json:"templateId,omitempty"`
	/** @description Razor template text to render when there is no templateId. */
	// @ApiMember(Description="Razor template text to render when there is no templateId.")
	Body *string `json:"body,omitempty"`
	/** @description Email subject / push title / SMS subject to render with body. Optional. */
	// @ApiMember(Description="Email subject / push title / SMS subject to render with body. Optional.")
	Subject *string `json:"subject,omitempty"`
	/** @description Sample data as a JSON object, read by the template as @Model. */
	// @ApiMember(Description="Sample data as a JSON object, read by the template as @Model.")
	SampleData *string `json:"sampleData,omitempty"`
}

func (RenderTemplatePreviewRequest) CreateResponse() (r RenderTemplatePreviewResponse) { return }
func (RenderTemplatePreviewRequest) HttpMethod() string                                { return "POST" }

/** @description MCP server endpoint (Streamable HTTP): JSON-RPC 2.0 over POST, server stream over GET, session end over DELETE. */
// @Route("/{version}/account/mcp", "POST")
// @Route("/{version}/account/mcp", "GET")
// @Route("/{version}/account/mcp", "DELETE")
// @Api(Description="MCP server endpoint (Streamable HTTP): JSON-RPC 2.0 over POST, server stream over GET, session end over DELETE.")
type McpRequest struct {
	Version       *string `json:"version,omitempty"`
	Toolsets      *string `json:"toolsets,omitempty"`
	RequestStream []byte  `json:"requestStream"`
}

func (McpRequest) CreateResponse() (r string) { return }
func (McpRequest) HttpMethod() string         { return "POST" }

/** @description Reads a project's AI Brief: the requirements, decisions and assumptions the assistant recorded from conversations, each with the chat turn, user and time it came from. */
// @Route("/{version}/projects/{projectId}/ai/brief", "GET")
// @Api(Description="Reads a project's AI Brief: the requirements, decisions and assumptions the assistant recorded from conversations, each with the chat turn, user and time it came from.")
type GetProjectBriefRequest struct {
	CodeMashRequestBase
	/** @description Return the Brief events after this sequence number as well (0 = all). Omit for the snapshot only. */
	// @ApiMember(Description="Return the Brief events after this sequence number as well (0 = all). Omit for the snapshot only.")
	SinceSeq *int64 `json:"sinceSeq,omitempty"`
}

func (GetProjectBriefRequest) CreateResponse() (r GetProjectBriefResponse) { return }
func (GetProjectBriefRequest) HttpMethod() string                          { return "GET" }

/** @description Lists the app templates: reviewed starting points for a whole backend (blog, CRM, HR …). */
// @Route("/{version}/account/ai/templates/apps", "GET")
// @Api(Description="Lists the app templates: reviewed starting points for a whole backend (blog, CRM, HR …).")
type GetAppTemplatesRequest struct {
	RequestBase
	/** @description A few words about the app being built. Templates whose tags match come first. Optional. */
	// @ApiMember(Description="A few words about the app being built. Templates whose tags match come first. Optional.")
	Query *string `json:"query,omitempty"`
}

func (GetAppTemplatesRequest) CreateResponse() (r GetAppTemplatesResponse) { return }
func (GetAppTemplatesRequest) HttpMethod() string                          { return "GET" }

/** @description Reads one app template: its guide and its collection specs. */
// @Route("/{version}/account/ai/templates/apps/{Id}", "GET")
// @Api(Description="Reads one app template: its guide and its collection specs.")
type GetAppTemplateRequest struct {
	RequestBase
	/** @description The template id, e.g. hr. */
	// @ApiMember(Description="The template id, e.g. hr.", IsRequired=true)
	Id string `json:"id"`
}

func (GetAppTemplateRequest) CreateResponse() (r GetAppTemplateResponse) { return }
func (GetAppTemplateRequest) HttpMethod() string                         { return "GET" }

/** @description Searches the schema registry: reviewed collection shapes to build from. */
// @Route("/{version}/account/ai/templates/schemas", "GET")
// @Api(Description="Searches the schema registry: reviewed collection shapes to build from.")
type SearchSchemaTemplatesRequest struct {
	RequestBase
	/** @description One or a few words, e.g. employee. Empty lists the first entities by id. */
	// @ApiMember(Description="One or a few words, e.g. employee. Empty lists the first entities by id.")
	Query *string `json:"query,omitempty"`
	/** @description How many hits to return: 10 by default, 25 at most. */
	// @ApiMember(Description="How many hits to return: 10 by default, 25 at most.")
	Take *int `json:"take,omitempty"`
}

func (SearchSchemaTemplatesRequest) CreateResponse() (r SearchSchemaTemplatesResponse) { return }
func (SearchSchemaTemplatesRequest) HttpMethod() string                                { return "GET" }

/** @description Reads schema registry entities with their related ones. */
// @Route("/{version}/account/ai/templates/schemas/graph", "GET")
// @Api(Description="Reads schema registry entities with their related ones.")
type GetEntityGraphRequest struct {
	RequestBase
	/** @description Comma-separated entity ids, e.g. blog_posts,comments. */
	// @ApiMember(Description="Comma-separated entity ids, e.g. blog_posts,comments.", IsRequired=true)
	Names string `json:"names"`
	/** @description 0 = named only, 1 = with directly related entities (default), 3 at most. */
	// @ApiMember(Description="0 = named only, 1 = with directly related entities (default), 3 at most.")
	Depth *int `json:"depth,omitempty"`
}

func (GetEntityGraphRequest) CreateResponse() (r GetEntityGraphResponse) { return }
func (GetEntityGraphRequest) HttpMethod() string                         { return "GET" }

/** @description Save a trigger on an AI project event */
// @Route("/{version}/ai/triggers", "POST")
// @Api(Description="Save a trigger on an AI project event")
// @DataContract
type SaveAiProjectTrigger struct {
	SaveTrigger
}

func (SaveAiProjectTrigger) CreateResponse() (r IdResponse) { return }
func (SaveAiProjectTrigger) HttpMethod() string             { return "POST" }

/** @description Gets the triggers on AI project events */
// @Route("/{version}/ai/triggers", "GET")
// @Api(Description="Gets the triggers on AI project events")
type GetAiProjectTriggers struct {
	GetTriggers
}

func (GetAiProjectTriggers) CreateResponse() (r GetAiTriggersResponse) { return }
func (GetAiProjectTriggers) HttpMethod() string                        { return "GET" }

/** @description Gets one trigger on an AI project event */
// @Route("/{version}/ai/triggers/{id}", "GET")
// @Api(Description="Gets one trigger on an AI project event")
type GetAiProjectTrigger struct {
	GetTrigger
}

func (GetAiProjectTrigger) CreateResponse() (r GetAiTriggerResponse) { return }
func (GetAiProjectTrigger) HttpMethod() string                       { return "GET" }

/** @description Enable a trigger on an AI project event */
// @Route("/{version}/ai/triggers/{triggerId}/enable", "PATCH")
// @Api(Description="Enable a trigger on an AI project event")
// @DataContract
type EnableAiProjectTrigger struct {
	EnableTrigger
}

func (EnableAiProjectTrigger) CreateResponse() (r EmptyResponse) { return }
func (EnableAiProjectTrigger) HttpMethod() string                { return "PATCH" }

/** @description Disable a trigger on an AI project event */
// @Route("/{version}/ai/triggers/{triggerId}/disable", "PATCH")
// @Api(Description="Disable a trigger on an AI project event")
// @DataContract
type DisableAiProjectTrigger struct {
	DisableTrigger
}

func (DisableAiProjectTrigger) CreateResponse() (r EmptyResponse) { return }
func (DisableAiProjectTrigger) HttpMethod() string                { return "PATCH" }

/** @description Delete a trigger on an AI project event */
// @Route("/{version}/ai/triggers/{triggerId}", "DELETE")
// @Api(Description="Delete a trigger on an AI project event")
// @DataContract
type DeleteAiProjectTrigger struct {
	DeleteTrigger
}

func (DeleteAiProjectTrigger) CreateResponse() (r EmptyResponse) { return }
func (DeleteAiProjectTrigger) HttpMethod() string                { return "DELETE" }

/** @description Starts a browser sign-in for the Norbix CLI (OAuth device authorization, RFC 8628): a device code for polling and a user code the person confirms on the dashboard. */
// @Route("/{version}/auth/device/start", "POST")
// @Api(Description="Starts a browser sign-in for the Norbix CLI (OAuth device authorization, RFC 8628): a device code for polling and a user code the person confirms on the dashboard.")
type AuthDeviceStartRequest struct {
	RequestBase
	/** @description Who asks, shown on the dashboard, e.g. "norbix-cli". 1–80 printable characters. */
	// @ApiMember(Description="Who asks, shown on the dashboard, e.g. \"norbix-cli\". 1–80 printable characters.", IsRequired=true)
	ClientName string `json:"clientName"`
	/** @description The computer name, shown on the dashboard and part of the AI service user's name (cleaned, at most 40 characters). */
	// @ApiMember(Description="The computer name, shown on the dashboard and part of the AI service user's name (cleaned, at most 40 characters).")
	DeviceName *string `json:"deviceName,omitempty"`
	/** @description The project the CLI wants to work in. It must be a project of the account of the person who allows the sign-in. */
	// @ApiMember(Description="The project the CLI wants to work in. It must be a project of the account of the person who allows the sign-in.")
	ProjectId *string `json:"projectId,omitempty"`
}

func (AuthDeviceStartRequest) CreateResponse() (r AuthDeviceStartResponse) { return }
func (AuthDeviceStartRequest) HttpMethod() string                          { return "POST" }

/** @description Polls a CLI browser sign-in (RFC 8628). Always HTTP 200: an error name (authorization_pending, slow_down, access_denied, expired_token, invalid_grant, invalid_request) or the tokens, once. */
// @Route("/{version}/auth/device/token", "POST")
// @Api(Description="Polls a CLI browser sign-in (RFC 8628). Always HTTP 200: an error name (authorization_pending, slow_down, access_denied, expired_token, invalid_grant, invalid_request) or the tokens, once.")
type AuthDeviceTokenRequest struct {
	RequestBase
	/** @description The deviceCode from POST /auth/device/start. */
	// @ApiMember(Description="The deviceCode from POST /auth/device/start.", IsRequired=true)
	DeviceCode string `json:"deviceCode"`
}

func (AuthDeviceTokenRequest) CreateResponse() (r AuthDeviceTokenResponse) { return }
func (AuthDeviceTokenRequest) HttpMethod() string                          { return "POST" }

/** @description The dashboard screen for a CLI browser sign-in: the client and computer that asked, and the roles the signed-in person may give. */
// @Route("/{version}/auth/device/consent", "GET")
// @Api(Description="The dashboard screen for a CLI browser sign-in: the client and computer that asked, and the roles the signed-in person may give.")
type AuthDeviceConsentRequest struct {
	RequestBase
	/** @description The code the terminal shows, XXXX-XXXX (case, spaces and the dash do not matter). */
	// @ApiMember(Description="The code the terminal shows, XXXX-XXXX (case, spaces and the dash do not matter).", IsRequired=true)
	UserCode string `json:"userCode"`
}

func (AuthDeviceConsentRequest) CreateResponse() (r AuthDeviceConsentResponse) { return }
func (AuthDeviceConsentRequest) HttpMethod() string                            { return "GET" }

/** @description The signed-in person's decision on a CLI browser sign-in: allow with Membership roles, or deny. */
// @Route("/{version}/auth/device/consent", "POST")
// @Api(Description="The signed-in person's decision on a CLI browser sign-in: allow with Membership roles, or deny.")
type AuthDeviceConsentDecisionRequest struct {
	RequestBase
	/** @description The code the terminal shows, XXXX-XXXX. */
	// @ApiMember(Description="The code the terminal shows, XXXX-XXXX.", IsRequired=true)
	UserCode string `json:"userCode"`
	/** @description allow | deny. */
	// @ApiMember(Description="allow | deny.", IsRequired=true)
	Decision string `json:"decision"`
	/** @description For allow: account role ids (acc_…_nr_…) to give. */
	// @ApiMember(Description="For allow: account role ids (acc_…_nr_…) to give.")
	AccountRoleIds []string `json:"accountRoleIds,omitempty"`
	/** @description For allow: project roles to give, [{ projectId, roleIds: [pr_…_nr_…] }]. */
	// @ApiMember(Description="For allow: project roles to give, [{ projectId, roleIds: [pr_…_nr_…] }].")
	ProjectRoles []AiProjectRoleIdsDto `json:"projectRoles,omitempty"`
}

func (AuthDeviceConsentDecisionRequest) CreateResponse() (r AuthDeviceConsentDecisionResponse) {
	return
}
func (AuthDeviceConsentDecisionRequest) HttpMethod() string { return "POST" }

/** @description OAuth protected-resource metadata (RFC 9728) for the Hub MCP endpoint. */
// @Route("/.well-known/oauth-protected-resource", "GET")
// @Route("/.well-known/oauth-protected-resource/{Path*}", "GET")
// @Api(Description="OAuth protected-resource metadata (RFC 9728) for the Hub MCP endpoint.")
type OAuthProtectedResourceMetadataRequest struct {
	Path *string `json:"path,omitempty"`
}

func (OAuthProtectedResourceMetadataRequest) CreateResponse() (r string) { return }
func (OAuthProtectedResourceMetadataRequest) HttpMethod() string         { return "GET" }

/** @description OAuth authorization-server metadata (RFC 8414). */
// @Route("/.well-known/oauth-authorization-server", "GET")
// @Route("/.well-known/oauth-authorization-server/{Path*}", "GET")
// @Api(Description="OAuth authorization-server metadata (RFC 8414).")
type OAuthAuthorizationServerMetadataRequest struct {
	Path *string `json:"path,omitempty"`
}

func (OAuthAuthorizationServerMetadataRequest) CreateResponse() (r string) { return }
func (OAuthAuthorizationServerMetadataRequest) HttpMethod() string         { return "GET" }

/** @description Registers an MCP client for OAuth (RFC 7591). Public clients only: PKCE, no secret. */
// @Route("/{version}/oauth/register", "POST")
// @Api(Description="Registers an MCP client for OAuth (RFC 7591). Public clients only: PKCE, no secret.")
type OAuthRegisterRequest struct {
	Version       *string `json:"version,omitempty"`
	RequestStream []byte  `json:"requestStream"`
}

func (OAuthRegisterRequest) CreateResponse() (r string) { return }
func (OAuthRegisterRequest) HttpMethod() string         { return "POST" }

/** @description OAuth authorization endpoint: checks the request and redirects to the dashboard consent screen. */
// @Route("/{version}/oauth/authorize", "GET")
// @Api(Description="OAuth authorization endpoint: checks the request and redirects to the dashboard consent screen.")
type OAuthAuthorizeRequest struct {
	Version *string `json:"version,omitempty"`
}

func (OAuthAuthorizeRequest) CreateResponse() (r string) { return }
func (OAuthAuthorizeRequest) HttpMethod() string         { return "GET" }

/** @description The dashboard consent screen for an AI tool: the client, where it returns to, and the roles the signed-in person may give. */
// @Route("/{version}/oauth/consent", "GET")
// @Api(Description="The dashboard consent screen for an AI tool: the client, where it returns to, and the roles the signed-in person may give.")
type OAuthConsentRequest struct {
	RequestBase
	/** @description OAuth response_type from the authorize request (must be "code"). */
	// @ApiMember(Description="OAuth response_type from the authorize request (must be \"code\").")
	ResponseType *string `json:"responseType,omitempty"`
	/** @description OAuth client_id from the authorize request. */
	// @ApiMember(Description="OAuth client_id from the authorize request.")
	ClientId *string `json:"clientId,omitempty"`
	/** @description OAuth redirect_uri from the authorize request. */
	// @ApiMember(Description="OAuth redirect_uri from the authorize request.")
	RedirectUri *string `json:"redirectUri,omitempty"`
	/** @description PKCE code_challenge from the authorize request. */
	// @ApiMember(Description="PKCE code_challenge from the authorize request.")
	CodeChallenge *string `json:"codeChallenge,omitempty"`
	/** @description PKCE code_challenge_method from the authorize request (must be "S256"). */
	// @ApiMember(Description="PKCE code_challenge_method from the authorize request (must be \"S256\").")
	CodeChallengeMethod *string `json:"codeChallengeMethod,omitempty"`
	/** @description OAuth state from the authorize request; returned to the client unchanged. */
	// @ApiMember(Description="OAuth state from the authorize request; returned to the client unchanged.")
	State *string `json:"state,omitempty"`
	/** @description OAuth resource (RFC 8707) from the authorize request. */
	// @ApiMember(Description="OAuth resource (RFC 8707) from the authorize request.")
	Resource *string `json:"resource,omitempty"`
	/** @description OAuth scope from the authorize request. */
	// @ApiMember(Description="OAuth scope from the authorize request.")
	Scope *string `json:"scope,omitempty"`
}

func (OAuthConsentRequest) CreateResponse() (r OAuthConsentResponse) { return }
func (OAuthConsentRequest) HttpMethod() string                       { return "GET" }

/** @description The signed-in person's decision on the consent screen: allow with roles, or deny. Returns the address to send the browser to. */
// @Route("/{version}/oauth/consent", "POST")
// @Api(Description="The signed-in person's decision on the consent screen: allow with roles, or deny. Returns the address to send the browser to.")
type OAuthConsentDecisionRequest struct {
	RequestBase
	/** @description OAuth response_type from the authorize request (must be "code"). */
	// @ApiMember(Description="OAuth response_type from the authorize request (must be \"code\").")
	ResponseType *string `json:"responseType,omitempty"`
	/** @description OAuth client_id from the authorize request. */
	// @ApiMember(Description="OAuth client_id from the authorize request.")
	ClientId *string `json:"clientId,omitempty"`
	/** @description OAuth redirect_uri from the authorize request. */
	// @ApiMember(Description="OAuth redirect_uri from the authorize request.")
	RedirectUri *string `json:"redirectUri,omitempty"`
	/** @description PKCE code_challenge from the authorize request. */
	// @ApiMember(Description="PKCE code_challenge from the authorize request.")
	CodeChallenge *string `json:"codeChallenge,omitempty"`
	/** @description PKCE code_challenge_method from the authorize request (must be "S256"). */
	// @ApiMember(Description="PKCE code_challenge_method from the authorize request (must be \"S256\").")
	CodeChallengeMethod *string `json:"codeChallengeMethod,omitempty"`
	/** @description OAuth state from the authorize request; returned to the client unchanged. */
	// @ApiMember(Description="OAuth state from the authorize request; returned to the client unchanged.")
	State *string `json:"state,omitempty"`
	/** @description OAuth resource (RFC 8707) from the authorize request. */
	// @ApiMember(Description="OAuth resource (RFC 8707) from the authorize request.")
	Resource *string `json:"resource,omitempty"`
	/** @description OAuth scope from the authorize request. */
	// @ApiMember(Description="OAuth scope from the authorize request.")
	Scope *string `json:"scope,omitempty"`
	/** @description The consentTicket from GET /oauth/consent. */
	// @ApiMember(Description="The consentTicket from GET /oauth/consent.", IsRequired=true)
	ConsentTicket string `json:"consentTicket"`
	/** @description allow | deny. */
	// @ApiMember(Description="allow | deny.", IsRequired=true)
	Decision string `json:"decision"`
	/** @description For allow: account role ids (acc_…_nr_…) to give. */
	// @ApiMember(Description="For allow: account role ids (acc_…_nr_…) to give.")
	AccountRoleIds []string `json:"accountRoleIds,omitempty"`
	/** @description For allow: project roles to give, [{ projectId, roleIds: [pr_…_nr_…] }]. */
	// @ApiMember(Description="For allow: project roles to give, [{ projectId, roleIds: [pr_…_nr_…] }].")
	ProjectRoles []AiProjectRoleIdsDto `json:"projectRoles,omitempty"`
}

func (OAuthConsentDecisionRequest) CreateResponse() (r OAuthConsentDecisionResponse) { return }
func (OAuthConsentDecisionRequest) HttpMethod() string                               { return "POST" }

/** @description OAuth token endpoint: authorization code (PKCE S256) or refresh token → access token. */
// @Route("/{version}/oauth/token", "POST")
// @Api(Description="OAuth token endpoint: authorization code (PKCE S256) or refresh token → access token.")
type OAuthTokenRequest struct {
	Version *string `json:"version,omitempty"`
}

func (OAuthTokenRequest) CreateResponse() (r string) { return }
func (OAuthTokenRequest) HttpMethod() string         { return "POST" }

/** @description OAuth token revocation (RFC 7009): revokes the grant behind a refresh or access token. */
// @Route("/{version}/oauth/revoke", "POST")
// @Api(Description="OAuth token revocation (RFC 7009): revokes the grant behind a refresh or access token.")
type OAuthRevokeRequest struct {
	Version *string `json:"version,omitempty"`
}

func (OAuthRevokeRequest) CreateResponse() (r string) { return }
func (OAuthRevokeRequest) HttpMethod() string         { return "POST" }

// @Route("/{version}/ai/integrations/embeddings/{Id}", "DELETE")
type DeleteEmbeddingIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Id of the embedding integration to delete. */
	// @ApiMember(Description="Id of the embedding integration to delete.")
	Id string `json:"id"`
}

func (DeleteEmbeddingIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteEmbeddingIntegrationRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/ai/integrations/embeddings/{Id}", "GET")
type GetEmbeddingIntegration struct {
	CodeMashRequestBase
	/** @description Id of the embedding integration to fetch. */
	// @ApiMember(Description="Id of the embedding integration to fetch.")
	Id string `json:"id"`
}

func (GetEmbeddingIntegration) CreateResponse() (r GetEmbeddingIntegrationResponse) { return }
func (GetEmbeddingIntegration) HttpMethod() string                                  { return "GET" }

// @Route("/{version}/ai/integrations/embeddings", "GET")
type GetEmbeddingIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetEmbeddingIntegrations) CreateResponse() (r GetEmbeddingIntegrationsResponse) { return }
func (GetEmbeddingIntegrations) HttpMethod() string                                   { return "GET" }

// @Route("/{version}/ai/integrations/embeddings", "POST")
// @DataContract
type SaveEmbeddingIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration EmbeddingIntegrationRequest `json:"integration"`
}

func (SaveEmbeddingIntegration) CreateResponse() (r IdResponse) { return }
func (SaveEmbeddingIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/ai/integrations/embeddings/{Id}/test", "POST")
type TestEmbeddingIntegration struct {
	CodeMashRequestBase
	/** @description Id of the embedding integration to test. */
	// @ApiMember(Description="Id of the embedding integration to test.")
	Id string `json:"id"`
}

func (TestEmbeddingIntegration) CreateResponse() (r TestEmbeddingIntegrationResponse) { return }
func (TestEmbeddingIntegration) HttpMethod() string                                   { return "POST" }

// @Route("/{version}/ai/integrations/llms/{Id}", "DELETE")
type DeleteLlmIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Id of the LLM integration to delete. */
	// @ApiMember(Description="Id of the LLM integration to delete.")
	Id string `json:"id"`
}

func (DeleteLlmIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteLlmIntegrationRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/ai/integrations/llms/{Id}/disable", "PUT")
type DisableLlmIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Id of the LLM integration to disable. */
	// @ApiMember(Description="Id of the LLM integration to disable.")
	Id string `json:"id"`
}

func (DisableLlmIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableLlmIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/ai/integrations/llms/{Id}/enable", "PUT")
type EnableLlmIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Id of the LLM integration to enable. */
	// @ApiMember(Description="Id of the LLM integration to enable.")
	Id string `json:"id"`
}

func (EnableLlmIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableLlmIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/ai/integrations/llms/{id}", "GET")
type GetLlmIntegration struct {
	CodeMashRequestBase
	/** @description Id of the LLM integration to fetch. */
	// @ApiMember(Description="Id of the LLM integration to fetch.")
	Id string `json:"id"`
}

func (GetLlmIntegration) CreateResponse() (r GetLlmIntegrationResponse) { return }
func (GetLlmIntegration) HttpMethod() string                            { return "GET" }

// @Route("/{version}/ai/integrations/llms/integrations", "GET")
type GetLlmIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetLlmIntegrations) CreateResponse() (r GetLlmIntegrationsResponse) { return }
func (GetLlmIntegrations) HttpMethod() string                             { return "GET" }

// @Route("/{version}/ai/integrations/llms/model-suggestions", "GET")
type GetLlmModelSuggestions struct {
	CodeMashRequestBase
	Provider *string `json:"provider,omitempty"`
}

func (GetLlmModelSuggestions) CreateResponse() (r GetLlmModelSuggestionsResponse) { return }
func (GetLlmModelSuggestions) HttpMethod() string                                 { return "GET" }

// @Route("/{version}/ai/integrations/llms/", "POST")
// @DataContract
type SaveLlmIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveLlmIntegration) CreateResponse() (r IdResponse) { return }
func (SaveLlmIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/ai/integrations/llms/{Id}/default", "PUT")
type SetLlmIntegrationAsDefaultRequest struct {
	CodeMashRequestBase
	/** @description Id of the LLM integration to make the default. */
	// @ApiMember(Description="Id of the LLM integration to make the default.")
	Id string `json:"id"`
}

func (SetLlmIntegrationAsDefaultRequest) CreateResponse() (r EmptyResponse) { return }
func (SetLlmIntegrationAsDefaultRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/ai/integrations/llms/test", "POST")
type TestLlmIntegration struct {
	CodeMashRequestBase
	/** @description Id of the LLM integration to test. */
	// @ApiMember(Description="Id of the LLM integration to test.")
	IntegrationId string `json:"integrationId"`
}

func (TestLlmIntegration) CreateResponse() (r TestLlmIntegrationResponse) { return }
func (TestLlmIntegration) HttpMethod() string                             { return "POST" }

// @Route("/{version}/ai/integrations/mcp/{Id}", "DELETE")
type DeleteMcpIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Id of the MCP integration to delete. */
	// @ApiMember(Description="Id of the MCP integration to delete.")
	Id string `json:"id"`
}

func (DeleteMcpIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteMcpIntegrationRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/ai/integrations/mcp/{Id}/disable", "PUT")
type DisableMcpIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Id of the MCP integration to disable. */
	// @ApiMember(Description="Id of the MCP integration to disable.")
	Id string `json:"id"`
}

func (DisableMcpIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableMcpIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/ai/integrations/mcp/{Id}/enable", "PUT")
type EnableMcpIntegrationRequest struct {
	CodeMashRequestBase
	/** @description Id of the MCP integration to enable. */
	// @ApiMember(Description="Id of the MCP integration to enable.")
	Id string `json:"id"`
}

func (EnableMcpIntegrationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableMcpIntegrationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/ai/integrations/mcp/{id}", "GET")
type GetMcpIntegration struct {
	CodeMashRequestBase
	/** @description Id of the MCP integration to fetch. */
	// @ApiMember(Description="Id of the MCP integration to fetch.")
	Id string `json:"id"`
}

func (GetMcpIntegration) CreateResponse() (r GetMcpIntegrationResponse) { return }
func (GetMcpIntegration) HttpMethod() string                            { return "GET" }

// @Route("/{version}/ai/integrations/mcp/integrations", "GET")
type GetMcpIntegrations struct {
	CodeMashListPaginationRequestBase
}

func (GetMcpIntegrations) CreateResponse() (r GetMcpIntegrationsResponse) { return }
func (GetMcpIntegrations) HttpMethod() string                             { return "GET" }

// @Route("/{version}/ai/integrations/mcp/", "POST")
// @DataContract
type SaveMcpIntegration struct {
	CodeMashRequestBase
	// @DataMember(Name="integration")
	Integration interface{} `json:"integration"`
}

func (SaveMcpIntegration) CreateResponse() (r IdResponse) { return }
func (SaveMcpIntegration) HttpMethod() string             { return "POST" }

// @Route("/{version}/ai/integrations/mcp/test", "POST")
type TestMcpIntegration struct {
	CodeMashRequestBase
	/** @description Id of the MCP integration to test. */
	// @ApiMember(Description="Id of the MCP integration to test.")
	IntegrationId string `json:"integrationId"`
}

func (TestMcpIntegration) CreateResponse() (r TestLlmIntegrationResponse) { return }
func (TestMcpIntegration) HttpMethod() string                             { return "POST" }

/** @description Gets the project's webhook integration */
// @Route("/{version}/webhooks/integration", "GET")
// @Api(Description="Gets the project's webhook integration")
type GetWebhookIntegration struct {
	CodeMashRequestBase
}

func (GetWebhookIntegration) CreateResponse() (r GetWebhookIntegrationResponse) { return }
func (GetWebhookIntegration) HttpMethod() string                                { return "GET" }

// @Route("/{version}/webhooks/integration/secret", "GET")
type RevealWebhookIntegrationSecretRequest struct {
	CodeMashRequestBase
}

func (RevealWebhookIntegrationSecretRequest) CreateResponse() (r RevealWebhookIntegrationSecretResponse) {
	return
}
func (RevealWebhookIntegrationSecretRequest) HttpMethod() string { return "GET" }

// @Route("/{version}/webhooks/integration/secret/rotate", "POST")
type RotateWebhookIntegrationSecretRequest struct {
	CodeMashRequestBase
}

func (RotateWebhookIntegrationSecretRequest) CreateResponse() (r RotateWebhookIntegrationSecretResponse) {
	return
}
func (RotateWebhookIntegrationSecretRequest) HttpMethod() string { return "POST" }

// @Route("/{version}/webhooks/integration/extra-headers", "PUT")
type UpdateWebhookIntegrationExtraHeadersRequest struct {
	CodeMashRequestBase
	/** @description The integration-wide static headers to send with every delivery. Pass an empty dictionary to clear all extra headers. */
	// @ApiMember(Description="The integration-wide static headers to send with every delivery. Pass an empty dictionary to clear all extra headers.")
	ExtraHeaders map[string]string `json:"extraHeaders,omitempty"`
}

func (UpdateWebhookIntegrationExtraHeadersRequest) CreateResponse() (r EmptyResponse) { return }
func (UpdateWebhookIntegrationExtraHeadersRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/webhooks/{source}/{integrationInstanceId}", "POST")
type ReceiveWebhook struct {
	Version               *string `json:"version,omitempty"`
	Source                string  `json:"source"`
	IntegrationInstanceId string  `json:"integrationInstanceId"`
	RequestStream         []byte  `json:"requestStream"`
}

func (ReceiveWebhook) CreateResponseVoid() {}
func (ReceiveWebhook) HttpMethod() string  { return "POST" }

// @Route("/{version}/webhooks/destinations/{DestinationId}/disable", "PUT")
type DisableWebhookDestinationRequest struct {
	CodeMashRequestBase
	/** @description The webhook destination id to disable, from get_webhook_integration. */
	// @ApiMember(Description="The webhook destination id to disable, from get_webhook_integration.", IsRequired=true)
	DestinationId string `json:"destinationId"`
}

func (DisableWebhookDestinationRequest) CreateResponse() (r EmptyResponse) { return }
func (DisableWebhookDestinationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/webhooks/destinations/{DestinationId}/enable", "PUT")
type EnableWebhookDestinationRequest struct {
	CodeMashRequestBase
	/** @description The webhook destination id to enable, from get_webhook_integration. */
	// @ApiMember(Description="The webhook destination id to enable, from get_webhook_integration.", IsRequired=true)
	DestinationId string `json:"destinationId"`
}

func (EnableWebhookDestinationRequest) CreateResponse() (r EmptyResponse) { return }
func (EnableWebhookDestinationRequest) HttpMethod() string                { return "PUT" }

// @Route("/{version}/webhooks/destinations/{DestinationId}", "DELETE")
type RemoveWebhookDestinationRequest struct {
	CodeMashRequestBase
	/** @description The webhook destination id to remove, from get_webhook_integration. */
	// @ApiMember(Description="The webhook destination id to remove, from get_webhook_integration.", IsRequired=true)
	DestinationId string `json:"destinationId"`
}

func (RemoveWebhookDestinationRequest) CreateResponse() (r EmptyResponse) { return }
func (RemoveWebhookDestinationRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/webhooks/destinations", "POST")
type SaveWebhookDestinationRequest struct {
	CodeMashRequestBase
	/** @description Existing destination id to overwrite, from get_webhook_integration. Omit to create a new destination. */
	// @ApiMember(Description="Existing destination id to overwrite, from get_webhook_integration. Omit to create a new destination.")
	DestinationId *string `json:"destinationId,omitempty"`
	/** @description Display name for the destination. */
	// @ApiMember(Description="Display name for the destination.", IsRequired=true)
	DestinationName string `json:"destinationName"`
	/** @description The HTTPS endpoint URL that will receive the webhook deliveries. */
	// @ApiMember(Description="The HTTPS endpoint URL that will receive the webhook deliveries.", IsRequired=true)
	EndpointUrl string `json:"endpointUrl"`
	/** @description The event names this destination subscribes to. Empty subscribes to none. */
	// @ApiMember(Description="The event names this destination subscribes to. Empty subscribes to none.")
	SelectedEvents []string `json:"selectedEvents"`
	/** @description Destination-specific static headers sent with every delivery to this destination. These win over the integration-wide extra headers on duplicate keys. */
	// @ApiMember(Description="Destination-specific static headers sent with every delivery to this destination. These win over the integration-wide extra headers on duplicate keys.")
	ExtraHeaders map[string]string `json:"extraHeaders,omitempty"`
	/** @description Whether this destination is enabled for delivery. Empty = true (enabled). */
	// @ApiMember(Description="Whether this destination is enabled for delivery. Empty = true (enabled).")
	IsEnabled *bool `json:"isEnabled,omitempty"`
}

func (SaveWebhookDestinationRequest) CreateResponse() (r SaveWebhookDestinationResponse) { return }
func (SaveWebhookDestinationRequest) HttpMethod() string                                 { return "POST" }

// @Route("/{version}/scheduler/disable", "PUT")
type DisableScheduler struct {
	CodeMashRequestBase
}

func (DisableScheduler) CreateResponse() (r EmptyResponse) { return }
func (DisableScheduler) HttpMethod() string                { return "PUT" }

// @Route("/{version}/scheduler/enable", "PUT")
type EnableScheduler struct {
	CodeMashRequestBase
}

func (EnableScheduler) CreateResponse() (r EmptyResponse) { return }
func (EnableScheduler) HttpMethod() string                { return "PUT" }

// @Route("/{version}/scheduler/tasks/{Id}", "DELETE")
type DeleteSchedulerTask struct {
	CodeMashRequestBase
	Id string `json:"id"`
}

func (DeleteSchedulerTask) CreateResponse() (r EmptyResponse) { return }
func (DeleteSchedulerTask) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/scheduler/tasks/{Id}/disable", "PUT")
type DisableSchedulerTask struct {
	CodeMashRequestBase
	Id string `json:"id"`
}

func (DisableSchedulerTask) CreateResponse() (r EmptyResponse) { return }
func (DisableSchedulerTask) HttpMethod() string                { return "PUT" }

// @Route("/{version}/scheduler/tasks/{Id}/enable", "PUT")
type EnableSchedulerTask struct {
	CodeMashRequestBase
	Id string `json:"id"`
}

func (EnableSchedulerTask) CreateResponse() (r EmptyResponse) { return }
func (EnableSchedulerTask) HttpMethod() string                { return "PUT" }

/** @description Gets a scheduled task by id */
// @Route("/{version}/scheduler/tasks/{id}", "GET")
// @Api(Description="Gets a scheduled task by id")
type GetSchedulerTask struct {
	CodeMashRequestBase
	Id string `json:"id"`
}

func (GetSchedulerTask) CreateResponse() (r GetSchedulerTaskResponse) { return }
func (GetSchedulerTask) HttpMethod() string                           { return "GET" }

/** @description Gets scheduled tasks */
// @Route("/{version}/scheduler/tasks", "GET")
// @Api(Description="Gets scheduled tasks")
type GetSchedulerTasks struct {
	CodeMashListPaginationRequestBase
	/** @description Optional filter — only return tasks of this type. */
	// @ApiMember(Description="Optional filter — only return tasks of this type.")
	Type *SchedulerTaskType `json:"type,omitempty"`
	/** @description Optional filter — only return tasks whose enabled state matches this value. */
	// @ApiMember(Description="Optional filter — only return tasks whose enabled state matches this value.")
	Enabled *bool `json:"enabled,omitempty"`
}

func (GetSchedulerTasks) CreateResponse() (r GetSchedulerTasksResponse) { return }
func (GetSchedulerTasks) HttpMethod() string                            { return "GET" }

/** @description Gets the latest runs of a scheduled task */
// @Route("/{version}/scheduler/tasks/{id}/runs", "GET")
// @Api(Description="Gets the latest runs of a scheduled task")
type GetSchedulerTaskRuns struct {
	CodeMashRequestBase
	Id string `json:"id"`
	/** @description How many runs to return, newest first: 1-50. Default 10. */
	// @ApiMember(DataType="integer", Description="How many runs to return, newest first: 1-50. Default 10.", Name="take", ParameterType="query")
	Take *int `json:"take,omitempty"`
}

func (GetSchedulerTaskRuns) CreateResponse() (r GetSchedulerTaskRunsResponse) { return }
func (GetSchedulerTaskRuns) HttpMethod() string                               { return "GET" }

/** @description Save scheduled task */
// @Route("/{version}/scheduler/tasks", "POST")
// @Api(Description="Save scheduled task")
// @DataContract
type SaveSchedulerTaskRequest struct {
	CodeMashRequestBase
	// @DataMember
	TaskId *string `json:"taskId,omitempty"`
	// @DataMember
	Name string `json:"name"`
	// @DataMember
	Description *string `json:"description,omitempty"`
	// @DataMember
	Cron string `json:"cron"`
	// @DataMember
	InitiatorUserId string `json:"initiatorUserId"`
	// @DataMember
	ExecutionIdentityId *string `json:"executionIdentityId,omitempty"`
	// @DataMember
	IsEnabled bool `json:"isEnabled,omitempty"`
	// @DataMember
	StopOnError bool `json:"stopOnError,omitempty"`
	// @DataMember
	EndsAtUnix *int64 `json:"endsAtUnix,omitempty"`
	// @DataMember
	Task interface{} `json:"task"`
}

func (SaveSchedulerTaskRequest) CreateResponse() (r IdResponse) { return }
func (SaveSchedulerTaskRequest) HttpMethod() string             { return "POST" }

// @Route("/{version}/resources/resolve", "POST")
type ResolveResources struct {
	CodeMashRequestBase
	Refs IReadOnlyList[interface{}] `json:"refs"`
}

func (ResolveResources) CreateResponse() (r ResolveResourcesResponse) { return }
func (ResolveResources) HttpMethod() string                           { return "POST" }

/** @description Reads which end-user AI plan one user gets and why */
// @Route("/{version}/membership/users/{userId}/ai-plan", "GET")
// @Api(Description="Reads which end-user AI plan one user gets and why")
type GetUserAiPlan struct {
	CodeMashRequestBase
	/** @description The human user id (ct_…). */
	// @ApiMember(Description="The human user id (ct_…).", IsRequired=true)
	UserId string `json:"userId"`
	/** @description Database integration id. Optional — defaults to the request environment's default integration. */
	// @ApiMember(Description="Database integration id. Optional — defaults to the request environment's default integration.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetUserAiPlan) CreateResponse() (r GetUserAiPlanResponse) { return }
func (GetUserAiPlan) HttpMethod() string                        { return "GET" }

/** @description Clear a contact's hard bounce */
// @Route("/{version}/membership/users/{contactId}/marketing-state/{channel}/clear-bounce", "POST")
// @Api(Description="Clear a contact's hard bounce")
type ClearContactBounceRequest struct {
	CodeMashRequestBase
	/** @description The contact id (ct_…) whose hard bounce is cleared. */
	// @ApiMember(Description="The contact id (ct_…) whose hard bounce is cleared.", IsRequired=true)
	ContactId string `json:"contactId"`
	/** @description Delivery channel: Email, Sms, or Push. */
	// @ApiMember(Description="Delivery channel: Email, Sms, or Push.", IsRequired=true)
	Channel string `json:"channel"`
}

func (ClearContactBounceRequest) CreateResponse() (r EmptyResponse) { return }
func (ClearContactBounceRequest) HttpMethod() string                { return "POST" }

/** @description Create a contact */
// @Route("/{version}/membership/users", "POST")
// @Api(Description="Create a contact")
type CreateContactRequest struct {
	CodeMashRequestBase
	/** @description Primary email address of the contact (optional if a phone is given). */
	// @ApiMember(Description="Primary email address of the contact (optional if a phone is given).")
	PrimaryEmail *string `json:"primaryEmail,omitempty"`
	/** @description Primary phone number in international format, e.g. +14155550123 (optional if an email is given). */
	// @ApiMember(Description="Primary phone number in international format, e.g. +14155550123 (optional if an email is given).")
	PrimaryPhone *string `json:"primaryPhone,omitempty"`
	/** @description Display name shown in the dashboard (optional). */
	// @ApiMember(Description="Display name shown in the dashboard (optional).")
	DisplayName *string `json:"displayName,omitempty"`
	/** @description Contact's first name (optional). */
	// @ApiMember(Description="Contact's first name (optional).")
	FirstName *string `json:"firstName,omitempty"`
	/** @description Contact's last name (optional). */
	// @ApiMember(Description="Contact's last name (optional).")
	LastName *string `json:"lastName,omitempty"`
	/** @description Tags to put on the new contact — free labels campaigns and segments select by, normalised like any tag. */
	// @ApiMember(Description="Tags to put on the new contact — free labels campaigns and segments select by, normalised like any tag.")
	Tags []string `json:"tags,omitempty"`
}

func (CreateContactRequest) CreateResponse() (r EmptyResponse) { return }
func (CreateContactRequest) HttpMethod() string                { return "POST" }

/** @description Archive a contact */
// @Route("/{version}/membership/users/{contactId}", "DELETE")
// @Api(Description="Archive a contact")
type DeleteContact struct {
	CodeMashRequestBase
	/** @description The contact id (ct_…) to archive. Get it from get_all_contacts. */
	// @ApiMember(Description="The contact id (ct_…) to archive. Get it from get_all_contacts.", IsRequired=true)
	ContactId string `json:"contactId"`
}

func (DeleteContact) CreateResponse() (r EmptyResponse) { return }
func (DeleteContact) HttpMethod() string                { return "DELETE" }

/** @description Get a contact */
// @Route("/{version}/membership/users/{contactId}", "GET")
// @Api(Description="Get a contact")
type GetContact struct {
	CodeMashRequestBase
	/** @description The contact id (ct_…) to fetch, or a login id (usr_…) — then the contact that owns that login is returned. Get it from get_all_contacts. */
	// @ApiMember(Description="The contact id (ct_…) to fetch, or a login id (usr_…) — then the contact that owns that login is returned. Get it from get_all_contacts.", IsRequired=true)
	ContactId string `json:"contactId"`
}

func (GetContact) CreateResponse() (r GetContactResponse) { return }
func (GetContact) HttpMethod() string                     { return "GET" }

/** @description List contacts */
// @Route("/{version}/membership/users", "GET")
// @Api(Description="List contacts")
type GetAllContacts struct {
	CodeMashRequestBase
	/** @description Cursor for the next page: pass the nextCursor from the previous call. Omit for the first page. */
	// @ApiMember(Description="Cursor for the next page: pass the nextCursor from the previous call. Omit for the first page.")
	StartingAfter *string `json:"startingAfter,omitempty"`
	/** @description How many contacts to return per page (default 50). */
	// @ApiMember(Description="How many contacts to return per page (default 50).")
	PageSize *int `json:"pageSize,omitempty"`
	/** @description Free text, case-insensitive: matches the email, phone, display / first / last / full name, or any login's user name or email; an exact contact id (ct_…) or login id (usr_…) finds that contact. */
	// @ApiMember(Description="Free text, case-insensitive: matches the email, phone, display / first / last / full name, or any login's user name or email; an exact contact id (ct_…) or login id (usr_…) finds that contact.")
	Search *string `json:"search,omitempty"`
	/** @description Case-insensitive part of the email (primary email or any login's email). */
	// @ApiMember(Description="Case-insensitive part of the email (primary email or any login's email).")
	Email *string `json:"email,omitempty"`
	/** @description Case-insensitive part of any login's user name. */
	// @ApiMember(Description="Case-insensitive part of any login's user name.")
	UserName *string `json:"userName,omitempty"`
	/** @description Login status names, any of: Registered, PendingValidation, Active, Unregistered, Suspended, InActive, Blocked. */
	// @ApiMember(Description="Login status names, any of: Registered, PendingValidation, Active, Unregistered, Suspended, InActive, Blocked.")
	Statuses []string `json:"statuses,omitempty"`
	/** @description Login type names, any of: Service, Email, UserName, Phone, Guest, Social. */
	// @ApiMember(Description="Login type names, any of: Service, Email, UserName, Phone, Guest, Social.")
	Types []string `json:"types,omitempty"`
	/** @description Composite project-role ids (pr_{project}_nr_{role}); the contact holds any of them. */
	// @ApiMember(Description="Composite project-role ids (pr_{project}_nr_{role}); the contact holds any of them.")
	RoleNames []string `json:"roleNames,omitempty"`
	/** @description Contact tags; the contact carries any of them. */
	// @ApiMember(Description="Contact tags; the contact carries any of them.")
	Tags []string `json:"tags,omitempty"`
}

func (GetAllContacts) CreateResponse() (r GetAllContactsResponse) { return }
func (GetAllContacts) HttpMethod() string                         { return "GET" }

/** @description Merge contacts */
// @Route("/{version}/membership/users/merge", "POST")
// @Api(Description="Merge contacts")
type MergeContactsRequest struct {
	CodeMashRequestBase
	/** @description The contact id (ct_…) that will remain after the merge (the survivor). */
	// @ApiMember(Description="The contact id (ct_…) that will remain after the merge (the survivor).", IsRequired=true)
	SurvivorId string `json:"survivorId"`
	/** @description The contact ids (ct_…) to merge into the survivor and archive. At least one. */
	// @ApiMember(Description="The contact ids (ct_…) to merge into the survivor and archive. At least one.", IsRequired=true)
	MergedIds []string `json:"mergedIds"`
}

func (MergeContactsRequest) CreateResponse() (r EmptyResponse) { return }
func (MergeContactsRequest) HttpMethod() string                { return "POST" }

/** @description Repair contact roles from their logins */
// @Route("/{version}/membership/users/repair-roles", "POST")
// @Api(Description="Repair contact roles from their logins")
type RepairContactRolesRequest struct {
	CodeMashRequestBase
	/** @description True = only count what would change. False = write. Empty = true (only count). */
	// @ApiMember(Description="True = only count what would change. False = write. Empty = true (only count).")
	DryRun *bool `json:"dryRun,omitempty"`
}

func (RepairContactRolesRequest) CreateResponse() (r RepairContactRolesResponse) { return }
func (RepairContactRolesRequest) HttpMethod() string                             { return "POST" }

/** @description Update a contact */
// @Route("/{version}/membership/users/{contactId}", "PATCH")
// @Api(Description="Update a contact")
type UpdateContactRequest struct {
	CodeMashRequestBase
	/** @description The contact id (ct_…) to update. Get it from get_all_contacts. */
	// @ApiMember(Description="The contact id (ct_…) to update. Get it from get_all_contacts.", IsRequired=true)
	ContactId string `json:"contactId"`
	/** @description Display name shown in the dashboard. */
	// @ApiMember(Description="Display name shown in the dashboard.")
	DisplayName *string `json:"displayName,omitempty"`
	/** @description First name. */
	// @ApiMember(Description="First name.")
	FirstName *string `json:"firstName,omitempty"`
	/** @description Last name. */
	// @ApiMember(Description="Last name.")
	LastName *string `json:"lastName,omitempty"`
	/** @description Full name (overrides first/last when set). */
	// @ApiMember(Description="Full name (overrides first/last when set).")
	FullName *string `json:"fullName,omitempty"`
	/** @description Company or organisation name. */
	// @ApiMember(Description="Company or organisation name.")
	Company *string `json:"company,omitempty"`
	/** @description Free-text internal notes about the contact. */
	// @ApiMember(Description="Free-text internal notes about the contact.")
	Notes *string `json:"notes,omitempty"`
	/** @description Gender: Male, Female or Other. */
	// @ApiMember(Description="Gender: Male, Female or Other.")
	Gender *string `json:"gender,omitempty"`
	/** @description Birth date as a unix timestamp in MILLISECONDS (UTC). */
	// @ApiMember(Description="Birth date as a unix timestamp in MILLISECONDS (UTC).")
	BirthDate *int64 `json:"birthDate,omitempty"`
	/** @description IANA time zone id, e.g. Europe/Vilnius. */
	// @ApiMember(Description="IANA time zone id, e.g. Europe/Vilnius.")
	TimeZone *string `json:"timeZone,omitempty"`
	/** @description Preferred language/locale code, e.g. en or en-US. */
	// @ApiMember(Description="Preferred language/locale code, e.g. en or en-US.")
	Language *string `json:"language,omitempty"`
	/** @description Address line 1 (street). */
	// @ApiMember(Description="Address line 1 (street).")
	AddressLine1 *string `json:"addressLine1,omitempty"`
	/** @description Address line 2 (apartment, suite, etc.). */
	// @ApiMember(Description="Address line 2 (apartment, suite, etc.).")
	AddressLine2 *string `json:"addressLine2,omitempty"`
	/** @description Country name or code. */
	// @ApiMember(Description="Country name or code.")
	Country *string `json:"country,omitempty"`
	/** @description City. */
	// @ApiMember(Description="City.")
	City *string `json:"city,omitempty"`
	/** @description State, region or province. */
	// @ApiMember(Description="State, region or province.")
	State *string `json:"state,omitempty"`
	/** @description Postal or ZIP code. */
	// @ApiMember(Description="Postal or ZIP code.")
	PostalCode *string `json:"postalCode,omitempty"`
}

func (UpdateContactRequest) CreateResponse() (r EmptyResponse) { return }
func (UpdateContactRequest) HttpMethod() string                { return "PATCH" }

/** @description Link a login to a contact */
// @Route("/{version}/membership/users/{contactId}/identities", "POST")
// @Api(Description="Link a login to a contact")
type AddContactIdentityRequest struct {
	CodeMashRequestBase
	/** @description The contact id (ct_…) to link the login to. */
	// @ApiMember(Description="The contact id (ct_…) to link the login to.", IsRequired=true)
	ContactId string `json:"contactId"`
	/** @description The login (identity) id (usr_…) to link to the contact. */
	// @ApiMember(Description="The login (identity) id (usr_…) to link to the contact.", IsRequired=true)
	AuthId string `json:"authId"`
}

func (AddContactIdentityRequest) CreateResponse() (r EmptyResponse) { return }
func (AddContactIdentityRequest) HttpMethod() string                { return "POST" }

/** @description Make a login the contact's primary */
// @Route("/{version}/membership/users/{contactId}/identities/{authId}/promote", "POST")
// @Api(Description="Make a login the contact's primary")
type PromoteContactIdentityRequest struct {
	CodeMashRequestBase
	/** @description The contact id (ct_…) whose login is being promoted. */
	// @ApiMember(Description="The contact id (ct_…) whose login is being promoted.", IsRequired=true)
	ContactId string `json:"contactId"`
	/** @description The linked login (identity) id (usr_…) to make primary. */
	// @ApiMember(Description="The linked login (identity) id (usr_…) to make primary.", IsRequired=true)
	AuthId string `json:"authId"`
}

func (PromoteContactIdentityRequest) CreateResponse() (r EmptyResponse) { return }
func (PromoteContactIdentityRequest) HttpMethod() string                { return "POST" }

/** @description Unlink a login from a contact */
// @Route("/{version}/membership/users/{contactId}/identities/{authId}", "DELETE")
// @Api(Description="Unlink a login from a contact")
type RemoveContactIdentityRequest struct {
	CodeMashRequestBase
	/** @description The contact id (ct_…) to unlink the login from. */
	// @ApiMember(Description="The contact id (ct_…) to unlink the login from.", IsRequired=true)
	ContactId string `json:"contactId"`
	/** @description The login (identity) id (usr_…) to unlink from the contact. */
	// @ApiMember(Description="The login (identity) id (usr_…) to unlink from the contact.", IsRequired=true)
	AuthId string `json:"authId"`
}

func (RemoveContactIdentityRequest) CreateResponse() (r EmptyResponse) { return }
func (RemoveContactIdentityRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/files/item/private", "POST")
type MakeFilePrivateRequest struct {
	CodeMashRequestBase
	/** @description The files integration the file lives on. */
	// @ApiMember(Description="The files integration the file lives on.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description Path of the file, relative to the integration. */
	// @ApiMember(Description="Path of the file, relative to the integration.", IsRequired=true)
	Path string `json:"path"`
}

func (MakeFilePrivateRequest) CreateResponse() (r EmptyResponse) { return }
func (MakeFilePrivateRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/files/item/public", "POST")
type MakeFilePublicRequest struct {
	CodeMashRequestBase
	/** @description The files integration the file lives on. */
	// @ApiMember(Description="The files integration the file lives on.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description Path of the file to publish, relative to the integration. */
	// @ApiMember(Description="Path of the file to publish, relative to the integration.", IsRequired=true)
	Path string `json:"path"`
}

func (MakeFilePublicRequest) CreateResponse() (r IdResponse) { return }
func (MakeFilePublicRequest) HttpMethod() string             { return "POST" }

// @Route("/{version}/files/folder/private", "POST")
type MakeFolderPrivateRequest struct {
	CodeMashRequestBase
	/** @description The files integration the folder lives on. */
	// @ApiMember(Description="The files integration the folder lives on.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description Folder prefix, relative to the integration. */
	// @ApiMember(Description="Folder prefix, relative to the integration.", IsRequired=true)
	Path string `json:"path"`
}

func (MakeFolderPrivateRequest) CreateResponse() (r EmptyResponse) { return }
func (MakeFolderPrivateRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/files/folder/public", "POST")
type MakeFolderPublicRequest struct {
	CodeMashRequestBase
	/** @description The files integration the folder lives on. */
	// @ApiMember(Description="The files integration the folder lives on.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description Folder prefix to publish, relative to the integration. */
	// @ApiMember(Description="Folder prefix to publish, relative to the integration.", IsRequired=true)
	Path string `json:"path"`
}

func (MakeFolderPublicRequest) CreateResponse() (r IdResponse) { return }
func (MakeFolderPublicRequest) HttpMethod() string             { return "POST" }

// @Route("/{version}/files/upload-link/commit", "POST")
type CommitFileUploadLink struct {
	CodeMashRequestBase
	/** @description The files integration id, as given to request_file_upload_link. */
	// @ApiMember(Description="The files integration id, as given to request_file_upload_link.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description The same Path as given to request_file_upload_link. */
	// @ApiMember(Description="The same Path as given to request_file_upload_link.", IsRequired=true)
	Path string `json:"path"`
	/** @description Optional. The name people see; the last part of Path when absent. */
	// @ApiMember(Description="Optional. The name people see; the last part of Path when absent.")
	FileName *string `json:"fileName,omitempty"`
}

func (CommitFileUploadLink) CreateResponse() (r EmptyResponse) { return }
func (CommitFileUploadLink) HttpMethod() string                { return "POST" }

// @Route("/{version}/files/item", "GET")
type GetFile struct {
	CodeMashRequestBase
	/** @description The files integration id to read from, from get_files_integrations. */
	// @ApiMember(Description="The files integration id to read from, from get_files_integrations.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description The path of the file to fetch metadata for. */
	// @ApiMember(Description="The path of the file to fetch metadata for.", IsRequired=true)
	Path string `json:"path"`
}

func (GetFile) CreateResponse() (r GetFileResponse) { return }
func (GetFile) HttpMethod() string                  { return "GET" }

// @Route("/{version}/files/folder", "GET")
type GetFolderFiles struct {
	CodeMashListPaginationRequestBase
	/** @description The files integration id to list from, from get_files_integrations. */
	// @ApiMember(Description="The files integration id to list from, from get_files_integrations.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description Path prefix to list. Empty / null lists the root. */
	// @ApiMember(Description="Path prefix to list. Empty / null lists the root.")
	Path *string `json:"path,omitempty"`
}

func (GetFolderFiles) CreateResponse() (r GetFolderFilesResponse) { return }
func (GetFolderFiles) HttpMethod() string                         { return "GET" }

// @Route("/{version}/files/import", "POST")
type ImportFileFromLink struct {
	CodeMashRequestBase
	/** @description The files integration id to store into, from get_files_integrations. */
	// @ApiMember(Description="The files integration id to store into, from get_files_integrations.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description The public https link of the file. Signed links are fine; their query is never shown or logged. */
	// @ApiMember(Description="The public https link of the file. Signed links are fine; their query is never shown or logged.", IsRequired=true)
	Url string `json:"url"`
	/** @description Where the file goes, folders included, e.g. marketing/launch/scene-1.mp4. */
	// @ApiMember(Description="Where the file goes, folders included, e.g. marketing/launch/scene-1.mp4.", IsRequired=true)
	Path string `json:"path"`
	/** @description Optional. The name people see; the last part of Path when absent. */
	// @ApiMember(Description="Optional. The name people see; the last part of Path when absent.")
	FileName *string `json:"fileName,omitempty"`
}

func (ImportFileFromLink) CreateResponse() (r ImportFileFromLinkResponse) { return }
func (ImportFileFromLink) HttpMethod() string                             { return "POST" }

// @Route("/{version}/files/upload-link", "POST")
type RequestFileUploadLink struct {
	CodeMashRequestBase
	/** @description The files integration id to store into, from get_files_integrations. */
	// @ApiMember(Description="The files integration id to store into, from get_files_integrations.", IsRequired=true)
	FilesIntegrationId string `json:"filesIntegrationId"`
	/** @description Where the file goes, folders included, e.g. marketing/launch/cover.png. */
	// @ApiMember(Description="Where the file goes, folders included, e.g. marketing/launch/cover.png.", IsRequired=true)
	Path string `json:"path"`
	/** @description The file's media type, e.g. image/png or video/mp4. Send the same value as the PUT's Content-Type header. */
	// @ApiMember(Description="The file's media type, e.g. image/png or video/mp4. Send the same value as the PUT's Content-Type header.", IsRequired=true)
	FileContentType string `json:"fileContentType"`
	/** @description Optional. How long the link works, in seconds (default 15 minutes). */
	// @ApiMember(Description="Optional. How long the link works, in seconds (default 15 minutes).")
	ExpirationSeconds *int `json:"expirationSeconds,omitempty"`
}

func (RequestFileUploadLink) CreateResponse() (r RequestFileUploadLinkResponse) { return }
func (RequestFileUploadLink) HttpMethod() string                                { return "POST" }

/** @description Database */
// @Route("/{version}/database/imports", "POST")
// @Api(Description="Database")
type CreateCollectionImport struct {
	CodeMashRequestBase
	/** @description The uploaded CSV's file ref, from the upload call. */
	// @ApiMember(Description="The uploaded CSV's file ref, from the upload call.", IsRequired=true)
	File FileResourceRefDto `json:"file"`
	/** @description The target schema id. */
	// @ApiMember(Description="The target schema id.", IsRequired=true)
	SchemaId string `json:"schemaId"`
	/** @description The target collection (schema) name. */
	// @ApiMember(Description="The target collection (schema) name.", IsRequired=true)
	CollectionName        string  `json:"collectionName"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description The CSV delimiter used at upload time. */
	// @ApiMember(Description="The CSV delimiter used at upload time.", IsRequired=true)
	Delimiter string `json:"delimiter"`
	HasHeader bool   `json:"hasHeader,omitempty"`
	/** @description Column → property mapping, frozen for this import. */
	// @ApiMember(Description="Column → property mapping, frozen for this import.", IsRequired=true)
	Mapping []ImportColumnMappingDto `json:"mapping"`
}

func (CreateCollectionImport) CreateResponse() (r IdResponse) { return }
func (CreateCollectionImport) HttpMethod() string             { return "POST" }

/** @description Database */
// @Route("/{version}/database/imports/{Id}", "DELETE")
// @Api(Description="Database")
type DeleteCollectionImportRequest struct {
	CodeMashRequestBase
	/** @description The import id (imp_…). */
	// @ApiMember(Description="The import id (imp_…).", IsRequired=true)
	Id                    string  `json:"id"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (DeleteCollectionImportRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteCollectionImportRequest) HttpMethod() string                { return "DELETE" }

/** @description Database */
// @Route("/{version}/database/imports/{Id}", "GET")
// @Api(Description="Database")
type GetCollectionImport struct {
	CodeMashRequestBase
	/** @description The import id (imp_…). */
	// @ApiMember(Description="The import id (imp_…).", IsRequired=true)
	Id                    string  `json:"id"`
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetCollectionImport) CreateResponse() (r GetCollectionImportResponse) { return }
func (GetCollectionImport) HttpMethod() string                              { return "GET" }

/** @description Database */
// @Route("/{version}/database/imports", "GET")
// @Api(Description="Database")
type GetCollectionImports struct {
	CodeMashListPaginationRequestBase
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetCollectionImports) CreateResponse() (r GetCollectionImportsResponse) { return }
func (GetCollectionImports) HttpMethod() string                               { return "GET" }

/** @description Database */
// @Route("/{version}/database/imports/upload-url", "POST")
// @Api(Description="Database")
type RequestImportUploadUrlRequest struct {
	CodeMashRequestBase
	FileAccountId *string `json:"fileAccountId,omitempty"`
	/** @description The original CSV file name, e.g. people.csv. */
	// @ApiMember(Description="The original CSV file name, e.g. people.csv.", IsRequired=true)
	FileName string `json:"fileName"`
}

func (RequestImportUploadUrlRequest) CreateResponse() (r RequestImportUploadUrlResponse) { return }
func (RequestImportUploadUrlRequest) HttpMethod() string                                 { return "POST" }

/** @description Database */
// @Route("/{version}/database/imports/analyze", "POST")
// @Api(Description="Database")
type AnalyzeImportFileRequest struct {
	CodeMashRequestBase
	/** @description The uploaded CSV's file ref, from the upload-url call. */
	// @ApiMember(Description="The uploaded CSV's file ref, from the upload-url call.", IsRequired=true)
	File FileResourceRefDto `json:"file"`
	/** @description The CSV delimiter, e.g. "," or ";". */
	// @ApiMember(Description="The CSV delimiter, e.g. \",\" or \";\".", IsRequired=true)
	Delimiter string `json:"delimiter"`
	/** @description Whether the first row is a header row. */
	// @ApiMember(Description="Whether the first row is a header row.")
	HasHeader bool `json:"hasHeader,omitempty"`
}

func (AnalyzeImportFileRequest) CreateResponse() (r AnalyzeImportFileResponse) { return }
func (AnalyzeImportFileRequest) HttpMethod() string                            { return "POST" }

/** @description Create email campaign */
// @Route("/{version}/notifications/email/campaigns", "POST")
// @Api(Description="Create email campaign")
// @DataContract
type CreateEmailCampaignRequest struct {
	CodeMashRequestBase
	// @DataMember
	Campaign interface{} `json:"campaign"`
	// @DataMember
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional. true sends the campaign now (or at a campaignTime sooner than the review window). Without it, a campaign created by an AI tool must be scheduled at least 24 hours ahead for role-based / all-users / collection audiences and at least 1 hour ahead for direct recipient lists, or it is rejected with CM-ERRORS-CAMPAIGNS-017. Set it only when the user explicitly asked to send now. */
	// @DataMember
	// @ApiMember(Description="Optional. true sends the campaign now (or at a campaignTime sooner than the review window). Without it, a campaign created by an AI tool must be scheduled at least 24 hours ahead for role-based / all-users / collection audiences and at least 1 hour ahead for direct recipient lists, or it is rejected with CM-ERRORS-CAMPAIGNS-017. Set it only when the user explicitly asked to send now.")
	SendNow *bool `json:"sendNow,omitempty"`
}

func (CreateEmailCampaignRequest) CreateResponse() (r IdResponse) { return }
func (CreateEmailCampaignRequest) HttpMethod() string             { return "POST" }

/** @description Deletes emails campaign from queue */
// @Route("/{version}/notifications/email/campaigns/{Id}", "DELETE")
// @Api(Description="Deletes emails campaign from queue")
// @DataContract
type DeleteEmailCampaignRequest struct {
	CodeMashRequestBase
	// @DataMember
	Id string `json:"id"`
	// @DataMember
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (DeleteEmailCampaignRequest) CreateResponse() (r EmptyResponse) { return }
func (DeleteEmailCampaignRequest) HttpMethod() string                { return "DELETE" }

/** @description Gets email campaign by id */
// @Route("/{version}/notifications/email/campaigns/{id}", "GET")
// @Api(Description="Gets email campaign by id")
type GetEmailCampaign struct {
	CodeMashRequestBase
	/** @description The campaign id. */
	// @ApiMember(Description="The campaign id.")
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetEmailCampaign) CreateResponse() (r GetEmailCampaignResponse) { return }
func (GetEmailCampaign) HttpMethod() string                           { return "GET" }

/** @description Gets email campaigns */
// @Route("/{version}/notifications/email/campaigns", "GET")
// @Api(Description="Gets email campaigns")
type GetEmailCampaigns struct {
	CodeMashListPaginationRequestBase
	/** @description Optional. When omitted, the project's default database integration is used (resolved server-side from the project state). */
	// @ApiMember(Description="Optional. When omitted, the project's default database integration is used (resolved server-side from the project state).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional: return only the campaign with this id. */
	// @ApiMember(Description="Optional: return only the campaign with this id.")
	CampaignId *string `json:"campaignId,omitempty"`
	/** @description Optional: only campaigns that targeted this email address. */
	// @ApiMember(Description="Optional: only campaigns that targeted this email address.")
	EmailAddress *string `json:"emailAddress,omitempty"`
	/** @description Optional: only campaigns built on this email template id. */
	// @ApiMember(Description="Optional: only campaigns built on this email template id.")
	TemplateId *string `json:"templateId,omitempty"`
	/** @description Optional lower bound for the campaign time, unix timestamp in seconds (UTC). */
	// @ApiMember(Description="Optional lower bound for the campaign time, unix timestamp in seconds (UTC).")
	From *int64 `json:"from,omitempty"`
	/** @description Optional upper bound for the campaign time, unix timestamp in seconds (UTC). */
	// @ApiMember(Description="Optional upper bound for the campaign time, unix timestamp in seconds (UTC).")
	To *int64 `json:"to,omitempty"`
}

func (GetEmailCampaigns) CreateResponse() (r GetEmailCampaignsResponse) { return }
func (GetEmailCampaigns) HttpMethod() string                            { return "GET" }

/** @description Get email campaign batches */
// @Route("/{version}/notifications/email/campaigns/{id}/batches", "GET")
// @Api(Description="Get email campaign batches")
type GetEmailCampaignBatches struct {
	CodeMashListPaginationRequestBase
	/** @description The email campaign id to list batches for. Get it from get_email_campaigns. */
	// @ApiMember(Description="The email campaign id to list batches for. Get it from get_email_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional batch id to filter to a single batch. Get it from a prior call to this tool. */
	// @ApiMember(Description="Optional batch id to filter to a single batch. Get it from a prior call to this tool.")
	BatchId *string `json:"batchId,omitempty"`
	/** @description Optional recipient email address to filter batches by. */
	// @ApiMember(Description="Optional recipient email address to filter batches by.")
	EmailAddress *string `json:"emailAddress,omitempty"`
}

func (GetEmailCampaignBatches) CreateResponse() (r GetEmailCampaignBatchesResponse) { return }
func (GetEmailCampaignBatches) HttpMethod() string                                  { return "GET" }

/** @description Get an email campaign batch notification */
// @Route("/{version}/notifications/email/campaigns/{id}/batches/{batchId}/{notificationId}", "GET")
// @Api(Description="Get an email campaign batch notification")
type GetEmailCampaignBatchNotification struct {
	CodeMashListPaginationRequestBase
	/** @description The email campaign id. Get it from get_email_campaigns. */
	// @ApiMember(Description="The email campaign id. Get it from get_email_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description The campaign batch id. Get it from get_email_campaign_batches. */
	// @ApiMember(Description="The campaign batch id. Get it from get_email_campaign_batches.", IsRequired=true)
	BatchId string `json:"batchId"`
	/** @description The notification id within the batch. Get it from get_email_campaign_batch_notifications. */
	// @ApiMember(Description="The notification id within the batch. Get it from get_email_campaign_batch_notifications.", IsRequired=true)
	NotificationId string `json:"notificationId"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetEmailCampaignBatchNotification) CreateResponse() (r GetEmailCampaignBatchNotificationResponse) {
	return
}
func (GetEmailCampaignBatchNotification) HttpMethod() string { return "GET" }

/** @description Get email campaign batch notifications */
// @Route("/{version}/notifications/email/campaigns/{id}/batches/{batchId}", "GET")
// @Api(Description="Get email campaign batch notifications")
type GetEmailCampaignBatchNotifications struct {
	CodeMashListPaginationRequestBase
	/** @description The email campaign id. Get it from get_email_campaigns. */
	// @ApiMember(Description="The email campaign id. Get it from get_email_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description The campaign batch id to list notifications for. Get it from get_email_campaign_batches. */
	// @ApiMember(Description="The campaign batch id to list notifications for. Get it from get_email_campaign_batches.", IsRequired=true)
	BatchId string `json:"batchId"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetEmailCampaignBatchNotifications) CreateResponse() (r GetEmailCampaignBatchNotificationsResponse) {
	return
}
func (GetEmailCampaignBatchNotifications) HttpMethod() string { return "GET" }

/** @description Get email campaign statistics */
// @Route("/{version}/notifications/email/campaigns/{id}/stats", "GET")
// @Api(Description="Get email campaign statistics")
type GetEmailCampaignStatistics struct {
	CodeMashRequestBase
	/** @description The email campaign id to get statistics for. Get it from get_email_campaigns. */
	// @ApiMember(Description="The email campaign id to get statistics for. Get it from get_email_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetEmailCampaignStatistics) CreateResponse() (r GetEmailCampaignStatisticsResponse) { return }
func (GetEmailCampaignStatistics) HttpMethod() string                                     { return "GET" }

/** @description Preview an email notification */
// @Route("/{version}/notifications/email/preview", "GET")
// @Api(Description="Preview an email notification")
type PreviewEmailNotification struct {
	RequestBase
	/** @description The signed preview link hash. With it the preview opens without sign-in: exactly one notification, until the link expires (30 days after sending). */
	// @ApiMember(Description="The signed preview link hash. With it the preview opens without sign-in: exactly one notification, until the link expires (30 days after sending).")
	Hash string `json:"hash"`
	/** @description Signed-in preview by id: the project id. With a hash it must match the hash. */
	// @ApiMember(Description="Signed-in preview by id: the project id. With a hash it must match the hash.")
	ProjectId *string `json:"projectId,omitempty"`
	/** @description Signed-in preview by id: the notification id (needs email:read). With a hash it must match the hash. */
	// @ApiMember(Description="Signed-in preview by id: the notification id (needs email:read). With a hash it must match the hash.")
	NotificationId *string `json:"notificationId,omitempty"`
}

func (PreviewEmailNotification) CreateResponse() (r PreviewEmailNotificationResponse) { return }
func (PreviewEmailNotification) HttpMethod() string                                   { return "GET" }

/** @description Retries the failed recipients of an email campaign */
// @Route("/{version}/notifications/email/campaigns/{Id}/retry-failed", "POST")
// @Api(Description="Retries the failed recipients of an email campaign")
// @DataContract
type RetryFailedEmailNotificationsRequest struct {
	CodeMashRequestBase
	/** @description The campaign id. Get it from get_email_campaigns. */
	// @DataMember
	// @ApiMember(Description="The campaign id. Get it from get_email_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @DataMember
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Your key for this request, at most 64 characters. The same key again returns the first answer and sends nothing; the same key with another body is refused (409). */
	// @DataMember
	// @ApiMember(Description="Your key for this request, at most 64 characters. The same key again returns the first answer and sends nothing; the same key with another body is refused (409).", IsRequired=true)
	IdempotencyKey string `json:"idempotencyKey"`
	/** @description Optional. Only these notification ids. Default: every failed recipient of the campaign. */
	// @DataMember
	// @ApiMember(Description="Optional. Only these notification ids. Default: every failed recipient of the campaign.")
	NotificationIds []string `json:"notificationIds,omitempty"`
	/** @description Optional, default false. Also retry recipients whose failure is Ambiguous (a timeout after the request was sent) — this MAY SEND A DUPLICATE. */
	// @DataMember
	// @ApiMember(Description="Optional, default false. Also retry recipients whose failure is Ambiguous (a timeout after the request was sent) — this MAY SEND A DUPLICATE.")
	IncludeAmbiguous *bool `json:"includeAmbiguous,omitempty"`
	/** @description Optional. Only these failure classes: Transient, Permanent, Unknown. Default: all three (Ambiguous only through includeAmbiguous). */
	// @DataMember
	// @ApiMember(Description="Optional. Only these failure classes: Transient, Permanent, Unknown. Default: all three (Ambiguous only through includeAmbiguous).")
	Categories []string `json:"categories,omitempty"`
}

func (RetryFailedEmailNotificationsRequest) CreateResponse() (r RetryFailedEmailNotificationsResponse) {
	return
}
func (RetryFailedEmailNotificationsRequest) HttpMethod() string { return "POST" }

/** @description Stops a running email campaign */
// @Route("/{version}/notifications/email/campaigns/{Id}/stop", "POST")
// @Api(Description="Stops a running email campaign")
// @DataContract
type StopEmailCampaignRequest struct {
	CodeMashRequestBase
	/** @description The campaign id to stop. */
	// @DataMember
	// @ApiMember(Description="The campaign id to stop.")
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @DataMember
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (StopEmailCampaignRequest) CreateResponse() (r EmptyResponse) { return }
func (StopEmailCampaignRequest) HttpMethod() string                { return "POST" }

/** @description Get email campaign messages */
// @Route("/{version}/notifications/emails/campaigns/{campaignId}/messages", "GET")
// @Api(Description="Get email campaign messages")
type GetEmailCampaignMessagesRequest struct {
	CodeMashListPaginationRequestBase
	/** @description The email campaign id. Get it from get_email_campaigns. */
	// @ApiMember(Description="The email campaign id. Get it from get_email_campaigns.", IsRequired=true)
	CampaignId string `json:"campaignId"`
	/** @description The campaign batch id to list messages for. Get it from get_email_campaign_batches. */
	// @ApiMember(Description="The campaign batch id to list messages for. Get it from get_email_campaign_batches.", IsRequired=true)
	CampaignBatchId string `json:"campaignBatchId"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetEmailCampaignMessagesRequest) CreateResponse() (r GetEmailCampaignMessagesResponse) { return }
func (GetEmailCampaignMessagesRequest) HttpMethod() string                                   { return "GET" }

/** @description Deletes sms campaign from queue */
// @Route("/{version}/notifications/sms/campaigns/{id}", "DELETE")
// @Api(Description="Deletes sms campaign from queue")
type DeleteSmsCampaign struct {
	CodeMashRequestBase
	/** @description The campaign id to delete. Get it from get_sms_campaigns. */
	// @ApiMember(Description="The campaign id to delete. Get it from get_sms_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (DeleteSmsCampaign) CreateResponse() (r EmptyResponse) { return }
func (DeleteSmsCampaign) HttpMethod() string                { return "DELETE" }

/** @description Get sms campaign by id */
// @Route("/{version}/notifications/sms/campaigns/{id}", "GET")
// @Api(Description="Get sms campaign by id")
type GetSmsCampaign struct {
	CodeMashRequestBase
	/** @description The campaign id. */
	// @ApiMember(Description="The campaign id.")
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetSmsCampaign) CreateResponse() (r GetSmsCampaignResponse) { return }
func (GetSmsCampaign) HttpMethod() string                         { return "GET" }

/** @description Gets sms campaigns */
// @Route("/{version}/notifications/sms/campaigns", "GET")
// @Api(Description="Gets sms campaigns")
type GetSmsCampaigns struct {
	CodeMashListPaginationRequestBase
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional: return only the campaign with this id. */
	// @ApiMember(Description="Optional: return only the campaign with this id.")
	CampaignId *string `json:"campaignId,omitempty"`
	/** @description Optional: only campaigns built on this SMS template id. */
	// @ApiMember(Description="Optional: only campaigns built on this SMS template id.")
	TemplateId *string `json:"templateId,omitempty"`
	/** @description Optional lower bound for the campaign time, unix timestamp in seconds (UTC). */
	// @ApiMember(Description="Optional lower bound for the campaign time, unix timestamp in seconds (UTC).")
	From *int64 `json:"from,omitempty"`
	/** @description Optional upper bound for the campaign time, unix timestamp in seconds (UTC). */
	// @ApiMember(Description="Optional upper bound for the campaign time, unix timestamp in seconds (UTC).")
	To *int64 `json:"to,omitempty"`
}

func (GetSmsCampaigns) CreateResponse() (r GetSmsCampaignsResponse) { return }
func (GetSmsCampaigns) HttpMethod() string                          { return "GET" }

/** @description Gets sms campaign batches */
// @Route("/{version}/notifications/sms/campaigns/{id}/batches", "GET")
// @Api(Description="Gets sms campaign batches")
type GetSmsCampaignBatches struct {
	CodeMashListPaginationRequestBase
	/** @description The campaign id. Get it from get_sms_campaigns. */
	// @ApiMember(Description="The campaign id. Get it from get_sms_campaigns.")
	Id *string `json:"id,omitempty"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetSmsCampaignBatches) CreateResponse() (r GetSmsCampaignBatchesResponse) { return }
func (GetSmsCampaignBatches) HttpMethod() string                                { return "GET" }

/** @description Gets sms campaign batch notification */
// @Route("/{version}/notifications/sms/campaigns/{id}/batches/{batchId}/{notificationId}", "GET")
// @Api(Description="Gets sms campaign batch notification")
type GetSmsCampaignBatchNotification struct {
	CodeMashListPaginationRequestBase
	/** @description The campaign id. Get it from get_sms_campaigns. */
	// @ApiMember(Description="The campaign id. Get it from get_sms_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description The campaign batch id. Get it from get_sms_campaign_batches. */
	// @ApiMember(Description="The campaign batch id. Get it from get_sms_campaign_batches.", IsRequired=true)
	BatchId string `json:"batchId"`
	/** @description The notification id. Get it from get_sms_campaign_batch_notifications. */
	// @ApiMember(Description="The notification id. Get it from get_sms_campaign_batch_notifications.", IsRequired=true)
	NotificationId string `json:"notificationId"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetSmsCampaignBatchNotification) CreateResponse() (r GetSmsCampaignBatchNotificationResponse) {
	return
}
func (GetSmsCampaignBatchNotification) HttpMethod() string { return "GET" }

/** @description Gets sms campaign batch notifications */
// @Route("/{version}/notifications/sms/campaigns/{id}/batches/{batchId}", "GET")
// @Api(Description="Gets sms campaign batch notifications")
type GetSmsCampaignBatchNotifications struct {
	CodeMashListPaginationRequestBase
	/** @description The campaign id. Get it from get_sms_campaigns. */
	// @ApiMember(Description="The campaign id. Get it from get_sms_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description The campaign batch id. Get it from get_sms_campaign_batches. */
	// @ApiMember(Description="The campaign batch id. Get it from get_sms_campaign_batches.", IsRequired=true)
	BatchId string `json:"batchId"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetSmsCampaignBatchNotifications) CreateResponse() (r GetSmsCampaignBatchNotificationsResponse) {
	return
}
func (GetSmsCampaignBatchNotifications) HttpMethod() string { return "GET" }

/** @description Get sms campaign statistics */
// @Route("/{version}/notifications/sms/campaigns/{id}/stats", "GET")
// @Api(Description="Get sms campaign statistics")
type GetSmsCampaignStatistics struct {
	CodeMashRequestBase
	/** @description The campaign id. Get it from get_sms_campaigns. */
	// @ApiMember(Description="The campaign id. Get it from get_sms_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetSmsCampaignStatistics) CreateResponse() (r GetSmsCampaignStatisticsResponse) { return }
func (GetSmsCampaignStatistics) HttpMethod() string                                   { return "GET" }

/** @description Returns SMS preview notification body */
// @Route("/{version}/notifications/sms/preview", "GET")
// @Api(Description="Returns SMS preview notification body")
type PreviewSmsNotification struct {
	RequestBase
	/** @description The signed preview link hash. With it the preview opens without sign-in: exactly one notification, until the link expires (30 days after sending). */
	// @ApiMember(Description="The signed preview link hash. With it the preview opens without sign-in: exactly one notification, until the link expires (30 days after sending).")
	Hash string `json:"hash"`
	/** @description Signed-in preview by id: the project id. With a hash it must match the hash. */
	// @ApiMember(Description="Signed-in preview by id: the project id. With a hash it must match the hash.")
	ProjectId *string `json:"projectId,omitempty"`
	/** @description Signed-in preview by id: the notification id (needs sms:read). With a hash it must match the hash. */
	// @ApiMember(Description="Signed-in preview by id: the notification id (needs sms:read). With a hash it must match the hash.")
	NotificationId *string `json:"notificationId,omitempty"`
}

func (PreviewSmsNotification) CreateResponse() (r PreviewSmsNotificationResponse) { return }
func (PreviewSmsNotification) HttpMethod() string                                 { return "GET" }

/** @description Retries the failed recipients of an SMS campaign */
// @Route("/{version}/notifications/sms/campaigns/{Id}/retry-failed", "POST")
// @Api(Description="Retries the failed recipients of an SMS campaign")
// @DataContract
type RetryFailedSmsNotificationsRequest struct {
	CodeMashRequestBase
	/** @description The campaign id. Get it from get_sms_campaigns. */
	// @DataMember
	// @ApiMember(Description="The campaign id. Get it from get_sms_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @DataMember
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Your key for this request, at most 64 characters. The same key again returns the first answer and sends nothing; the same key with another body is refused (409). */
	// @DataMember
	// @ApiMember(Description="Your key for this request, at most 64 characters. The same key again returns the first answer and sends nothing; the same key with another body is refused (409).", IsRequired=true)
	IdempotencyKey string `json:"idempotencyKey"`
	/** @description Optional. Only these notification ids. Default: every failed recipient of the campaign. */
	// @DataMember
	// @ApiMember(Description="Optional. Only these notification ids. Default: every failed recipient of the campaign.")
	NotificationIds []string `json:"notificationIds,omitempty"`
	/** @description Optional, default false. Also retry recipients whose failure is Ambiguous (a timeout after the request was sent) — this MAY SEND A DUPLICATE. */
	// @DataMember
	// @ApiMember(Description="Optional, default false. Also retry recipients whose failure is Ambiguous (a timeout after the request was sent) — this MAY SEND A DUPLICATE.")
	IncludeAmbiguous *bool `json:"includeAmbiguous,omitempty"`
	/** @description Optional. Only these failure classes: Transient, Permanent, Unknown. Default: all three (Ambiguous only through includeAmbiguous). */
	// @DataMember
	// @ApiMember(Description="Optional. Only these failure classes: Transient, Permanent, Unknown. Default: all three (Ambiguous only through includeAmbiguous).")
	Categories []string `json:"categories,omitempty"`
}

func (RetryFailedSmsNotificationsRequest) CreateResponse() (r RetryFailedSmsNotificationsResponse) {
	return
}
func (RetryFailedSmsNotificationsRequest) HttpMethod() string { return "POST" }

/** @description Stops a running SMS campaign */
// @Route("/{version}/notifications/sms/campaigns/{Id}/stop", "POST")
// @Api(Description="Stops a running SMS campaign")
type StopSmsCampaignRequest struct {
	CodeMashRequestBase
	/** @description The campaign id to stop. */
	// @ApiMember(Description="The campaign id to stop.")
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (StopSmsCampaignRequest) CreateResponse() (r EmptyResponse) { return }
func (StopSmsCampaignRequest) HttpMethod() string                { return "POST" }

/** @description Gets the sms notifications */
// @Route("/{version}/notifications/sms/campaigns/{campaignId}/messages", "GET")
// @Api(Description="Gets the sms notifications")
type GetSmsCampaignMessagesRequest struct {
	CodeMashListPaginationRequestBase
	/** @description The campaign id. Get it from get_sms_campaigns. */
	// @ApiMember(Description="The campaign id. Get it from get_sms_campaigns.", IsRequired=true)
	CampaignId string `json:"campaignId"`
	/** @description The campaign batch id. Get it from get_sms_campaign_batches. */
	// @ApiMember(Description="The campaign batch id. Get it from get_sms_campaign_batches.", IsRequired=true)
	CampaignBatchId string `json:"campaignBatchId"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetSmsCampaignMessagesRequest) CreateResponse() (r GetSmsCampaignMessagesResponse) { return }
func (GetSmsCampaignMessagesRequest) HttpMethod() string                                 { return "GET" }

/** @description Count the devices a push campaign audience would reach */
// @Route("/{version}/notifications/push/campaigns/audience-count", "POST")
// @Api(Description="Count the devices a push campaign audience would reach")
// @DataContract
type GetPushCampaignAudienceCountRequest struct {
	CodeMashRequestBase
	/** @description The audience, in the same shape as CreatePushCampaignRequest.campaign. Template and send options are ignored. */
	// @DataMember
	// @ApiMember(Description="The audience, in the same shape as CreatePushCampaignRequest.campaign. Template and send options are ignored.")
	Campaign PushCampaignRequest `json:"campaign"`
	/** @description Optional. When omitted, the default database integration for the request's environment is used. */
	// @DataMember
	// @ApiMember(Description="Optional. When omitted, the default database integration for the request's environment is used.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetPushCampaignAudienceCountRequest) CreateResponse() (r GetPushCampaignAudienceCountResponse) {
	return
}
func (GetPushCampaignAudienceCountRequest) HttpMethod() string { return "POST" }

/** @description Create push campaign */
// @Route("/{version}/notifications/push/campaigns", "POST")
// @Api(Description="Create push campaign")
// @DataContract
type CreatePushCampaignRequest struct {
	CodeMashRequestBase
	// @DataMember
	Campaign PushCampaignRequest `json:"campaign"`
	// @DataMember
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional. true sends the campaign now (or at a campaignTime sooner than the review window). Without it, a campaign created by an AI tool must be scheduled at least 24 hours ahead for role-based / all-users / collection audiences and at least 1 hour ahead for direct recipient lists, or it is rejected with CM-ERRORS-CAMPAIGNS-017. Set it only when the user explicitly asked to send now. */
	// @DataMember
	// @ApiMember(Description="Optional. true sends the campaign now (or at a campaignTime sooner than the review window). Without it, a campaign created by an AI tool must be scheduled at least 24 hours ahead for role-based / all-users / collection audiences and at least 1 hour ahead for direct recipient lists, or it is rejected with CM-ERRORS-CAMPAIGNS-017. Set it only when the user explicitly asked to send now.")
	SendNow *bool `json:"sendNow,omitempty"`
}

func (CreatePushCampaignRequest) CreateResponse() (r IdResponse) { return }
func (CreatePushCampaignRequest) HttpMethod() string             { return "POST" }

/** @description Deletes push campaign from queue */
// @Route("/{version}/notifications/push/campaigns/{Id}", "DELETE")
// @Api(Description="Deletes push campaign from queue")
// @DataContract
type DeletePushCampaignRequest struct {
	CodeMashRequestBase
	/** @description The push campaign id to delete. Get it from get_push_campaigns. */
	// @DataMember
	// @ApiMember(Description="The push campaign id to delete. Get it from get_push_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (DeletePushCampaignRequest) CreateResponse() (r EmptyResponse) { return }
func (DeletePushCampaignRequest) HttpMethod() string                { return "DELETE" }

/** @description Gets push campaign by id */
// @Route("/{version}/notifications/push/campaigns/{id}", "GET")
// @Api(Description="Gets push campaign by id")
type GetPushCampaign struct {
	CodeMashRequestBase
	/** @description The campaign id. */
	// @ApiMember(Description="The campaign id.")
	Id string `json:"id"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetPushCampaign) CreateResponse() (r GetPushCampaignResponse) { return }
func (GetPushCampaign) HttpMethod() string                          { return "GET" }

/** @description Gets push campaigns */
// @Route("/{version}/notifications/push/campaigns", "GET")
// @Api(Description="Gets push campaigns")
type GetPushCampaigns struct {
	CodeMashListPaginationRequestBase
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional: only campaigns built on this push template id. */
	// @ApiMember(Description="Optional: only campaigns built on this push template id.")
	TemplateId *string `json:"templateId,omitempty"`
	/** @description Optional lower bound for the campaign time, unix timestamp in seconds (UTC). */
	// @ApiMember(Description="Optional lower bound for the campaign time, unix timestamp in seconds (UTC).")
	From *int64 `json:"from,omitempty"`
	/** @description Optional upper bound for the campaign time, unix timestamp in seconds (UTC). */
	// @ApiMember(Description="Optional upper bound for the campaign time, unix timestamp in seconds (UTC).")
	To *int64 `json:"to,omitempty"`
}

func (GetPushCampaigns) CreateResponse() (r GetPushCampaignsResponse) { return }
func (GetPushCampaigns) HttpMethod() string                           { return "GET" }

/** @description Gets push campaign batches */
// @Route("/{version}/notifications/push/campaigns/{id}/batches", "GET")
// @Api(Description="Gets push campaign batches")
type GetPushCampaignBatches struct {
	CodeMashListPaginationRequestBase
	/** @description The push campaign id to list batches for. Get it from get_push_campaigns. */
	// @ApiMember(Description="The push campaign id to list batches for. Get it from get_push_campaigns.")
	Id string `json:"id"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Optional: only return the batch with this id. */
	// @ApiMember(Description="Optional: only return the batch with this id.")
	BatchId *string `json:"batchId,omitempty"`
}

func (GetPushCampaignBatches) CreateResponse() (r GetPushCampaignBatchesResponse) { return }
func (GetPushCampaignBatches) HttpMethod() string                                 { return "GET" }

/** @description Gets a push campaign batch notification */
// @Route("/{version}/notifications/push/campaigns/{id}/batches/{batchId}/{notificationId}", "GET")
// @Api(Description="Gets a push campaign batch notification")
type GetPushCampaignBatchNotification struct {
	CodeMashListPaginationRequestBase
	/** @description The push campaign id. Get it from get_push_campaigns. */
	// @ApiMember(Description="The push campaign id. Get it from get_push_campaigns.")
	Id string `json:"id"`
	/** @description The batch id. Get it from get_push_campaign_batches. */
	// @ApiMember(Description="The batch id. Get it from get_push_campaign_batches.")
	BatchId string `json:"batchId"`
	/** @description The notification id within the batch. */
	// @ApiMember(Description="The notification id within the batch.")
	NotificationId string `json:"notificationId"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetPushCampaignBatchNotification) CreateResponse() (r GetPushCampaignBatchNotificationResponse) {
	return
}
func (GetPushCampaignBatchNotification) HttpMethod() string { return "GET" }

/** @description Gets push campaign batch notifications */
// @Route("/{version}/notifications/push/campaigns/{id}/batches/{batchId}", "GET")
// @Api(Description="Gets push campaign batch notifications")
type GetPushCampaignBatchNotifications struct {
	CodeMashListPaginationRequestBase
	/** @description The push campaign id. Get it from get_push_campaigns. */
	// @ApiMember(Description="The push campaign id. Get it from get_push_campaigns.")
	Id string `json:"id"`
	/** @description The batch id to list notifications for. Get it from get_push_campaign_batches. */
	// @ApiMember(Description="The batch id to list notifications for. Get it from get_push_campaign_batches.")
	BatchId string `json:"batchId"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetPushCampaignBatchNotifications) CreateResponse() (r GetPushCampaignBatchNotificationsResponse) {
	return
}
func (GetPushCampaignBatchNotifications) HttpMethod() string { return "GET" }

/** @description Get push campaign statistics */
// @Route("/{version}/notifications/push/campaigns/{id}/stats", "GET")
// @Api(Description="Get push campaign statistics")
type GetPushCampaignStatistics struct {
	CodeMashRequestBase
	/** @description The push campaign id to get statistics for. Get it from get_push_campaigns. */
	// @ApiMember(Description="The push campaign id to get statistics for. Get it from get_push_campaigns.")
	Id string `json:"id"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetPushCampaignStatistics) CreateResponse() (r GetPushCampaignStatisticsResponse) { return }
func (GetPushCampaignStatistics) HttpMethod() string                                    { return "GET" }

/** @description Returns push preview notification */
// @Route("/{version}/notifications/push/preview", "GET")
// @Api(Description="Returns push preview notification")
type PreviewPushNotification struct {
	RequestBase
	/** @description The signed preview link hash. With it the preview opens without sign-in: exactly one notification, until the link expires (30 days after sending). */
	// @ApiMember(Description="The signed preview link hash. With it the preview opens without sign-in: exactly one notification, until the link expires (30 days after sending).")
	Hash string `json:"hash"`
	/** @description Signed-in preview by id: the project id. With a hash it must match the hash. */
	// @ApiMember(Description="Signed-in preview by id: the project id. With a hash it must match the hash.")
	ProjectId *string `json:"projectId,omitempty"`
	/** @description Signed-in preview by id: the notification id (needs push:read). With a hash it must match the hash. */
	// @ApiMember(Description="Signed-in preview by id: the notification id (needs push:read). With a hash it must match the hash.")
	NotificationId *string `json:"notificationId,omitempty"`
}

func (PreviewPushNotification) CreateResponse() (r PreviewPushNotificationResponse) { return }
func (PreviewPushNotification) HttpMethod() string                                  { return "GET" }

/** @description Retries the failed recipients of a push campaign */
// @Route("/{version}/notifications/push/campaigns/{Id}/retry-failed", "POST")
// @Api(Description="Retries the failed recipients of a push campaign")
// @DataContract
type RetryFailedPushNotificationsRequest struct {
	CodeMashRequestBase
	/** @description The campaign id. Get it from get_push_campaigns. */
	// @DataMember
	// @ApiMember(Description="The campaign id. Get it from get_push_campaigns.", IsRequired=true)
	Id string `json:"id"`
	/** @description Optional. Omit to use the project default database integration (resolved per environment). */
	// @DataMember
	// @ApiMember(Description="Optional. Omit to use the project default database integration (resolved per environment).")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
	/** @description Your key for this request, at most 64 characters. The same key again returns the first answer and sends nothing; the same key with another body is refused (409). */
	// @DataMember
	// @ApiMember(Description="Your key for this request, at most 64 characters. The same key again returns the first answer and sends nothing; the same key with another body is refused (409).", IsRequired=true)
	IdempotencyKey string `json:"idempotencyKey"`
	/** @description Optional. Only these notification ids. Default: every failed recipient of the campaign. */
	// @DataMember
	// @ApiMember(Description="Optional. Only these notification ids. Default: every failed recipient of the campaign.")
	NotificationIds []string `json:"notificationIds,omitempty"`
	/** @description Optional, default false. Also retry recipients whose failure is Ambiguous (a timeout after the request was sent) — this MAY SEND A DUPLICATE. */
	// @DataMember
	// @ApiMember(Description="Optional, default false. Also retry recipients whose failure is Ambiguous (a timeout after the request was sent) — this MAY SEND A DUPLICATE.")
	IncludeAmbiguous *bool `json:"includeAmbiguous,omitempty"`
	/** @description Optional. Only these failure classes: Transient, Permanent, Unknown. Default: all three (Ambiguous only through includeAmbiguous). */
	// @DataMember
	// @ApiMember(Description="Optional. Only these failure classes: Transient, Permanent, Unknown. Default: all three (Ambiguous only through includeAmbiguous).")
	Categories []string `json:"categories,omitempty"`
}

func (RetryFailedPushNotificationsRequest) CreateResponse() (r RetryFailedPushNotificationsResponse) {
	return
}
func (RetryFailedPushNotificationsRequest) HttpMethod() string { return "POST" }

/** @description Stops a running push campaign */
// @Route("/{version}/notifications/push/campaigns/{Id}/stop", "POST")
// @Api(Description="Stops a running push campaign")
// @DataContract
type StopPushCampaignRequest struct {
	CodeMashRequestBase
	/** @description The campaign id to stop. */
	// @DataMember
	// @ApiMember(Description="The campaign id to stop.")
	Id string `json:"id"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @DataMember
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (StopPushCampaignRequest) CreateResponse() (r EmptyResponse) { return }
func (StopPushCampaignRequest) HttpMethod() string                { return "POST" }

/** @description Gets push campaign messages */
// @Route("/{version}/notifications/push/campaigns/{campaignId}/messages", "GET")
// @Api(Description="Gets push campaign messages")
type GetPushCampaignMessagesRequest struct {
	CodeMashListPaginationRequestBase
	/** @description The push campaign id. Get it from get_push_campaigns. */
	// @ApiMember(Description="The push campaign id. Get it from get_push_campaigns.")
	CampaignId string `json:"campaignId"`
	/** @description Optional: restrict results to this batch id. Get it from get_push_campaign_batches. */
	// @ApiMember(Description="Optional: restrict results to this batch id. Get it from get_push_campaign_batches.")
	CampaignBatchId string `json:"campaignBatchId"`
	/** @description Optional database integration id; omit to use the project's default. */
	// @ApiMember(Description="Optional database integration id; omit to use the project's default.")
	DatabaseIntegrationId *string `json:"databaseIntegrationId,omitempty"`
}

func (GetPushCampaignMessagesRequest) CreateResponse() (r GetPushCampaignMessagesResponse) { return }
func (GetPushCampaignMessagesRequest) HttpMethod() string                                  { return "GET" }

// @Route("/{version}/compliance/settings", "GET")
type GetComplianceSettings struct {
	CodeMashRequestBase
}

func (GetComplianceSettings) CreateResponse() (r GetComplianceSettingsResponse) { return }
func (GetComplianceSettings) HttpMethod() string                                { return "GET" }

// @Route("/{version}/compliance/retention", "DELETE")
type RemoveRetentionWindowRequest struct {
	CodeMashRequestBase
	DataKind string `json:"dataKind"`
}

func (RemoveRetentionWindowRequest) CreateResponse() (r EmptyResponse) { return }
func (RemoveRetentionWindowRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/compliance/retention", "POST")
type SaveRetentionWindowRequest struct {
	CodeMashRequestBase
	DataKind string `json:"dataKind"`
	Days     int    `json:"days,omitempty"`
	Action   string `json:"action"`
}

func (SaveRetentionWindowRequest) CreateResponse() (r EmptyResponse) { return }
func (SaveRetentionWindowRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/regimes", "POST")
type AssignRegimeRequest struct {
	CodeMashRequestBase
	Regime string `json:"regime"`
}

func (AssignRegimeRequest) CreateResponse() (r EmptyResponse) { return }
func (AssignRegimeRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/regimes", "DELETE")
type ClearRegimeRequest struct {
	CodeMashRequestBase
	Regime string `json:"regime"`
}

func (ClearRegimeRequest) CreateResponse() (r EmptyResponse) { return }
func (ClearRegimeRequest) HttpMethod() string                { return "DELETE" }

// @Route("/{version}/compliance/purposes", "POST")
type DefineConsentPurposeRequest struct {
	CodeMashRequestBase
	Key             string   `json:"key"`
	Name            string   `json:"name"`
	Channel         string   `json:"channel"`
	MappedTags      []string `json:"mappedTags"`
	RegulatoryBasis []string `json:"regulatoryBasis"`
	Description     *string  `json:"description,omitempty"`
}

func (DefineConsentPurposeRequest) CreateResponse() (r EmptyResponse) { return }
func (DefineConsentPurposeRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/purposes/deprecate", "POST")
type DeprecateConsentPurposeRequest struct {
	CodeMashRequestBase
	Key string `json:"key"`
}

func (DeprecateConsentPurposeRequest) CreateResponse() (r EmptyResponse) { return }
func (DeprecateConsentPurposeRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/holds", "GET")
type GetLegalHolds struct {
	CodeMashRequestBase
}

func (GetLegalHolds) CreateResponse() (r GetLegalHoldsResponse) { return }
func (GetLegalHolds) HttpMethod() string                        { return "GET" }

// @Route("/{version}/compliance/holds", "POST")
type PlaceLegalHoldRequest struct {
	CodeMashRequestBase
	SubjectKind string `json:"subjectKind"`
	SubjectId   string `json:"subjectId"`
	Reason      string `json:"reason"`
}

func (PlaceLegalHoldRequest) CreateResponse() (r EmptyResponse) { return }
func (PlaceLegalHoldRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/holds/release", "POST")
type ReleaseLegalHoldRequest struct {
	CodeMashRequestBase
	HoldId string `json:"holdId"`
}

func (ReleaseLegalHoldRequest) CreateResponse() (r EmptyResponse) { return }
func (ReleaseLegalHoldRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/dsar/approve", "POST")
type ApproveDsarRequestRequest struct {
	CodeMashRequestBase
	RequestId string `json:"requestId"`
}

func (ApproveDsarRequestRequest) CreateResponse() (r EmptyResponse) { return }
func (ApproveDsarRequestRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/dsar/reject", "POST")
type RejectDsarRequestRequest struct {
	CodeMashRequestBase
	RequestId string `json:"requestId"`
	Reason    string `json:"reason"`
}

func (RejectDsarRequestRequest) CreateResponse() (r EmptyResponse) { return }
func (RejectDsarRequestRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/dsar", "GET")
type GetDsarRequests struct {
	CodeMashRequestBase
}

func (GetDsarRequests) CreateResponse() (r GetDsarRequestsResponse) { return }
func (GetDsarRequests) HttpMethod() string                          { return "GET" }

// @Route("/{version}/compliance/dsar", "POST")
type OpenDsarRequestRequest struct {
	CodeMashRequestBase
	SubjectKind string `json:"subjectKind"`
	SubjectId   string `json:"subjectId"`
}

func (OpenDsarRequestRequest) CreateResponse() (r EmptyResponse) { return }
func (OpenDsarRequestRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/audit", "GET")
type GetComplianceAuditLog struct {
	CodeMashRequestBase
	From        *time.Time `json:"from,omitempty"`
	To          *time.Time `json:"to,omitempty"`
	SubjectKind *string    `json:"subjectKind,omitempty"`
	SubjectId   *string    `json:"subjectId,omitempty"`
	Limit       int        `json:"limit,omitempty"`
}

func (GetComplianceAuditLog) CreateResponse() (r GetComplianceAuditLogResponse) { return }
func (GetComplianceAuditLog) HttpMethod() string                                { return "GET" }

// @Route("/{version}/compliance/account", "GET")
type GetAccountCompliance struct {
	RequestBase
}

func (GetAccountCompliance) CreateResponse() (r GetAccountComplianceResponse) { return }
func (GetAccountCompliance) HttpMethod() string                               { return "GET" }

// @Route("/{version}/compliance/account/dsar-policy", "POST")
type SaveDsarPolicyRequest struct {
	RequestBase
	Mode      string `json:"mode"`
	DelayDays int    `json:"delayDays,omitempty"`
}

func (SaveDsarPolicyRequest) CreateResponse() (r EmptyResponse) { return }
func (SaveDsarPolicyRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/compliance/account/incident-routing", "POST")
type SaveIncidentRoutingRequest struct {
	RequestBase
	AutoForwardAdvisories bool    `json:"autoForwardAdvisories,omitempty"`
	SecurityContact       *string `json:"securityContact,omitempty"`
}

func (SaveIncidentRoutingRequest) CreateResponse() (r EmptyResponse) { return }
func (SaveIncidentRoutingRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/support/cases/{CaseId}/close", "POST")
type CloseSupportCaseRequest struct {
	RequestBase
	CaseId string `json:"caseId"`
}

func (CloseSupportCaseRequest) CreateResponse() (r EmptyResponse) { return }
func (CloseSupportCaseRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/support/cases/{CaseId}/reopen", "POST")
type ReopenSupportCaseRequest struct {
	RequestBase
	CaseId string `json:"caseId"`
	Reason string `json:"reason"`
}

func (ReopenSupportCaseRequest) CreateResponse() (r EmptyResponse) { return }
func (ReopenSupportCaseRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/support/cases/{CaseId}/resolve", "POST")
type ResolveSupportCaseRequest struct {
	RequestBase
	CaseId     string             `json:"caseId"`
	Resolution *CaseResolutionDto `json:"resolution,omitempty"`
}

func (ResolveSupportCaseRequest) CreateResponse() (r EmptyResponse) { return }
func (ResolveSupportCaseRequest) HttpMethod() string                { return "POST" }

// @Route("/{version}/support/cases/{CaseId}/messages", "POST")
type AppendSupportCaseMessageRequest struct {
	RequestBase
	CaseId  string `json:"caseId"`
	Message string `json:"message"`
}

func (AppendSupportCaseMessageRequest) CreateResponse() (r IdResponse) { return }
func (AppendSupportCaseMessageRequest) HttpMethod() string             { return "POST" }

// @Route("/{version}/support/cases/{CaseId}", "GET")
type GetSupportCase struct {
	RequestBase
	CaseId string `json:"caseId"`
}

func (GetSupportCase) CreateResponse() (r GetSupportCaseResponse) { return }
func (GetSupportCase) HttpMethod() string                         { return "GET" }

// @Route("/{version}/support/cases", "GET")
type GetSupportCases struct {
	RequestBase
	PagingArgs *PagingArgs `json:"pagingArgs,omitempty"`
}

func (GetSupportCases) CreateResponse() (r GetSupportCasesResponse) { return }
func (GetSupportCases) HttpMethod() string                          { return "GET" }

// @Route("/{version}/support/cases", "POST")
type OpenSupportCaseRequest struct {
	RequestBase
	Kind      string  `json:"kind"`
	Severity  string  `json:"severity"`
	Subject   string  `json:"subject"`
	Message   string  `json:"message"`
	ProjectId *string `json:"projectId,omitempty"`
}

func (OpenSupportCaseRequest) CreateResponse() (r IdResponse) { return }
func (OpenSupportCaseRequest) HttpMethod() string             { return "POST" }

/** @description Report a problem in Norbix itself to Norbix support. */
// @Route("/{version}/support/issues", "POST")
// @Api(Description="Report a problem in Norbix itself to Norbix support.")
// @DataContract
type ReportNorbixIssueRequest struct {
	RequestBase
	// @DataMember
	Subject string `json:"subject"`
	// @DataMember
	Message string `json:"message"`
	// @DataMember
	Kind *string `json:"kind,omitempty"`
	// @DataMember
	Severity *string `json:"severity,omitempty"`
	// @DataMember
	ProjectId *string `json:"projectId,omitempty"`
	// @DataMember
	Source *string `json:"source,omitempty"`
	// @DataMember
	Automatic *bool `json:"automatic,omitempty"`
	// @DataMember
	ReportedBy *string `json:"reportedBy,omitempty"`
	// @DataMember
	Evidence map[string]string `json:"evidence,omitempty"`
}

func (ReportNorbixIssueRequest) CreateResponse() (r ReportNorbixIssueResponse) { return }
func (ReportNorbixIssueRequest) HttpMethod() string                            { return "POST" }

// @Route("/{version}/support/cases/{CaseId}/attachments", "POST")
type AddSupportCaseAttachmentRequest struct {
	RequestBase
	CaseId string `json:"caseId"`
}

func (AddSupportCaseAttachmentRequest) CreateResponse() (r IdResponse) { return }
func (AddSupportCaseAttachmentRequest) HttpMethod() string             { return "POST" }

// @Route("/{version}/support/cases/{CaseId}/attachments", "GET")
type GetSupportCaseAttachmentsRequest struct {
	RequestBase
	CaseId string `json:"caseId"`
}

func (GetSupportCaseAttachmentsRequest) CreateResponse() (r GetSupportCaseAttachmentsResponse) {
	return
}
func (GetSupportCaseAttachmentsRequest) HttpMethod() string { return "GET" }

// @Route("/{version}/support/cases/{CaseId}/attachments/{AttachmentId}/download", "GET")
type DownloadSupportCaseAttachmentRequest struct {
	RequestBase
	CaseId       string `json:"caseId"`
	AttachmentId string `json:"attachmentId"`
}

func (DownloadSupportCaseAttachmentRequest) CreateResponse() (r []byte) { return }
func (DownloadSupportCaseAttachmentRequest) HttpMethod() string         { return "GET" }

// @Route("/{version}/support/cases/{CaseId}/attachments/{AttachmentId}", "DELETE")
type DeleteSupportCaseAttachmentRequest struct {
	RequestBase
	CaseId       string `json:"caseId"`
	AttachmentId string `json:"attachmentId"`
}

func (DeleteSupportCaseAttachmentRequest) CreateResponse() (r IdResponse) { return }
func (DeleteSupportCaseAttachmentRequest) HttpMethod() string             { return "DELETE" }

// @Route("/{version}/diagnostics/packs", "GET")
type GetDiagnosticPacks struct {
	CodeMashRequestBase
}

func (GetDiagnosticPacks) CreateResponse() (r GetDiagnosticPacksResponse) { return }
func (GetDiagnosticPacks) HttpMethod() string                             { return "GET" }

// @Route("/{version}/diagnostics/packs/{PackName}/run", "POST")
type RunDiagnosticPackRequest struct {
	CodeMashRequestBase
	PackName    string  `json:"packName"`
	PackVersion *int    `json:"packVersion,omitempty"`
	CaseId      *string `json:"caseId,omitempty"`
}

func (RunDiagnosticPackRequest) CreateResponse() (r RunDiagnosticPackResponse) { return }
func (RunDiagnosticPackRequest) HttpMethod() string                            { return "POST" }

// @Route("/{version}/diagnostics/echo", "GET")
type GetDiagnosticEcho struct {
	CodeMashRequestBase
	CaseId *string `json:"caseId,omitempty"`
}

func (GetDiagnosticEcho) CreateResponse() (r GetDiagnosticEchoResponse) { return }
func (GetDiagnosticEcho) HttpMethod() string                            { return "GET" }

// @Route("/{version}/diagnostics/events", "GET")
type ReadDiagnosticEventsRequest struct {
	CodeMashRequestBase
	Stream string  `json:"stream"`
	From   int64   `json:"from,omitempty"`
	Count  int     `json:"count,omitempty"`
	CaseId *string `json:"caseId,omitempty"`
}

func (ReadDiagnosticEventsRequest) CreateResponse() (r ReadDiagnosticEventsResponse) { return }
func (ReadDiagnosticEventsRequest) HttpMethod() string                               { return "GET" }

// @Route("/{version}/diagnostics/logs", "GET")
type QueryDiagnosticLogsRequest struct {
	CodeMashListPaginationRequestBase
	Level            *string    `json:"level,omitempty"`
	Module           *string    `json:"module,omitempty"`
	LogCorrelationId *string    `json:"logCorrelationId,omitempty"`
	EventCode        *string    `json:"eventCode,omitempty"`
	Search           *string    `json:"search,omitempty"`
	FromUtc          *time.Time `json:"fromUtc,omitempty"`
	ToUtc            *time.Time `json:"toUtc,omitempty"`
	CaseId           *string    `json:"caseId,omitempty"`
}

func (QueryDiagnosticLogsRequest) CreateResponse() (r QueryDiagnosticLogsResponse) { return }
func (QueryDiagnosticLogsRequest) HttpMethod() string                              { return "GET" }

// @Route("/{version}/diagnostics/redis", "GET")
type InspectDiagnosticRedisRequest struct {
	CodeMashRequestBase
	KeyPattern string  `json:"keyPattern"`
	CaseId     *string `json:"caseId,omitempty"`
}

func (InspectDiagnosticRedisRequest) CreateResponse() (r InspectDiagnosticRedisResponse) { return }
func (InspectDiagnosticRedisRequest) HttpMethod() string                                 { return "GET" }

// @Route("/{version}/diagnostics/health/{CheckId}", "POST")
type RunDiagnosticHealthCheckRequest struct {
	CodeMashRequestBase
	CheckId string  `json:"checkId"`
	CaseId  *string `json:"caseId,omitempty"`
}

func (RunDiagnosticHealthCheckRequest) CreateResponse() (r RunDiagnosticHealthCheckResponse) { return }
func (RunDiagnosticHealthCheckRequest) HttpMethod() string                                   { return "POST" }
