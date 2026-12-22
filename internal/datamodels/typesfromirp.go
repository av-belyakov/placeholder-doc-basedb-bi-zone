package datamodels

/***
* Структуры относящиеся к типу Incident
***/

// VerifiedBiZoneIRPIncident основной объект типа 'Incident'
type VerifiedBiZoneIRPIncident struct {
	Event Event `json:"event"` // не стандартное поле для IRP BI.ZONE (временное решение)
	AdditionalInformation
	Tags                      []IRPTagType       `json:"tags,omitempty"`
	Watchers                  []WatchersType     `json:"watchers,omitempty"`
	ObservedIocs              []ObservedIocsType `json:"observed_iocs,omitempty"`
	SecondaryCategoryRef      []CategoryRefType  `json:"secondary_category_ref,omitempty"`
	KeyField                  []string           `json:"keyfield,omitempty"`
	ActivityDetected          []string           `json:"activity_detected,omitempty"`
	PlatformHostname          []string           `json:"platform_hostname,omitempty"`
	SecondaryCategory         []string           `json:"secondary_category,omitempty"`
	DetectionRules            []uint64           `json:"detection_rules,omitempty"`
	Emls                      []any              `json:"emls,omitempty"`
	Slas                      []any              `json:"slas,omitempty"`
	Badges                    []any              `json:"badges,omitempty"`
	WatchersId                []any              `json:"watchers_id,omitempty"`
	Attachments               []any              `json:"attachments,omitempty"`
	ParsedActivityDetected    []any              `json:"parsed_activity_detected,omitempty"`
	IssueTypeRef              IssueTypeRefType   `json:"issue_type_ref,omitzero"`
	ResolutionNameRef         CategoryRefType    `json:"resolution_name_ref,omitzero"`
	PrimaryCategoryRef        CategoryRefType    `json:"primary_category_ref,omitzero"`
	Created                   string             `json:"created,omitzero"`                      // дата создания (формат RFC3339) или ISO 8601
	Updated                   string             `json:"updated,omitzero"`                      // дата обновления (формат RFC3339) или ISO 8601
	Timestamp                 string             `json:"timestamp,omitzero"`                    // временная метка (формат RFC3339) или ISO 8601
	UpdatedAll                string             `json:"updated_all,omitzero"`                  // дата обновления (формат RFC3339) или ISO 8601
	DetectionDate             string             `json:"detection_date,omitzero"`               // дата обнаружения (формат RFC3339) или ISO 8601
	FirstSentNotificationTime string             `json:"first_sent_notification_time,omitzero"` // первая дата отправки сообщения (формат RFC3339) или ISO 8601
	Key                       string             `json:"key,omitzero"`
	Status                    string             `json:"status,omitzero"`
	Summary                   string             `json:"summary,omitzero"`
	TenantId                  string             `json:"tenant_id,omitzero"`
	Priority                  string             `json:"priority,omitzero"`
	IssueType                 string             `json:"issue_type,omitzero"`
	Description               string             `json:"description,omitzero"`
	RenderedDescription       string             `json:"rendered_description,omitzero"`
	StatusDescription         string             `json:"status_description,omitzero"`
	AssigneeDisplayName       string             `json:"assignee_displayName,omitzero"`
	ReporterDisplayName       string             `json:"reporter_displayName,omitzero"`
	CreatorDisplayName        string             `json:"creator_displayName,omitzero"`
	ReporterEmailAddress      string             `json:"reporter_emailAddress,omitzero"`
	PrimaryCategory           string             `json:"primary_category,omitzero"`
	ResolutionDetailed        string             `json:"resolution_detailed,omitzero"`
	PlatformUrl               string             `json:"platform_url,omitzero"`
	AttackType                string             `json:"attack_type,omitzero"`
	CustomerStarRatingComment string             `json:"customer_star_rating_comment,omitzero"`
	Recommendations           string             `json:"recommendations,omitzero"`
	AffectedService           string             `json:"affected_service,omitzero"`
	FakeAsPath                string             `json:"fake_as_path,omitzero"`
	FakePrefix                string             `json:"fake_prefix,omitzero"`
	FpType                    string             `json:"fp_type,omitzero"`
	LookingGlass              string             `json:"looking_glass,omitzero"`
	SpamRecipients            string             `json:"spam_recipients,omitzero"`
	TLP                       string             `json:"tlp,omitzero"`
	UsualPrefix               string             `json:"usual_prefix,omitzero"`
	UsualAsPath               string             `json:"usual_as_path,omitzero"`
	Source                    string             `json:"source,omitzero"`
	ExternalId                string             `json:"external_id,omitzero"`
	UnderlineSource           string             `json:"underline_source,omitzero"`
	GossopkaKey               string             `json:"gossopka_key,omitzero"`
	Assignee                  string             `json:"assignee,omitzero"`
	GossopkaId                string             `json:"gossopka_id,omitzero"`
	MitreCov                  string             `json:"mitre_cov,omitzero"`
	GossopkaErrors            string             `json:"gossopka_errors,omitzero"`
	ResolutionDate            string             `json:"resolutiondate,omitzero"`
	Service                   string             `json:"service,omitzero"`
	GtiId                     string             `json:"gti_id,omitzero"`
	ResolutionName            string             `json:"resolution_name,omitzero"`
	GtiSendTime               string             `json:"gti_send_time,omitzero"`
	GossopkaSendTime          string             `json:"gossopka_send_time,omitzero"`
	CustomerStarRating        string             `json:"customer_star_rating,omitzero"`
	ResponseTeam              string             `json:"response_team,omitzero"`
	GossopkaKeyLink           string             `json:"gossopka_key_link,omitzero"`
	ID                        uint64             `json:"id"`
	System                    uint64             `json:"system"`
	IsVisibleForCustomer      bool               `json:"is_visible_for_customer"`
	ShowGossopkaButton        bool               `json:"show_gossopka_button"`
	CancelGossopkaSendButton  bool               `json:"cancel_gossopka_send_button"`
	ShowGtiButton             bool               `json:"show_gti_button"`
}

type IssueTypeRefType struct {
	Id          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type CategoryRefType struct {
	Id          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type ObservedIocsType struct {
	Category []string `json:"category,omitempty"`
	Ioc      string   `json:"ioc"`
	IocType  string   `json:"ioc_type"`
}

type WatchersType struct {
	Email      string `json:"email"`
	LastName   string `json:"last_name"`
	Username   string `json:"username"`
	FirstName  string `json:"first_name"`
	Patronimic string `json:"patronimic"`
	Id         uint64 `json:"id"`
	IsActive   bool   `json:"is_active"`
}

// ------ временное решение ------

// Event не стандартное поле для IRP BI.ZONE (добавлено времено)
type Event struct {
	Object EventObject `json:"object"`
	/*+*/ StartDate string `json:"startDate"` //	e.StartDate = supportingfunctions.GetDateTimeFormatRFC3339(int64(tmp))
	ObjectId        string `json:"objectId"`
	Operation       string `json:"operation"`
}

type EventObject struct {
	/*+*/ CreatedAt string `json:"createdAt,omitempty"` //дата создания в формате RFC3339
	/*+*/ Status string `json:"status,omitempty"` //статус
	/*+*/ Title string `json:"title,omitempty"` //заголовок
	/*+*/ Description string `json:"description,omitempty"` //описание
	/*+*/ CaseId string/*uint64*/ `json:"caseId,omitempty"` //уникальный идентификатор дела
	/*+*/ Severity uint64 `json:"severity,omitempty"` //строгость
}
