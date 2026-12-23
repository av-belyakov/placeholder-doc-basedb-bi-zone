package handlers

import (
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/datamodels"
)

// NewListBiZoneHandlerIncident начальный обработчик событий топика 'socd-soar-prod-issue-v1'
func NewListBiZoneHandlerIncident(i *datamodels.VerifiedBiZoneIRPIncident) map[string][]func(any) error {
	return map[string][]func(any) error{
		"id":  {i.SetAnyID},
		"tlp": {i.SetAnyTLP},
		"key": {
			i.SetAnyKey,
			i.Event.Object.SetAnyCaseId, // временное решение
		},
		"gti_id": {i.SetAnyGtiId},
		"status": {
			i.SetAnyStatus,
			i.Event.Object.SetAnyStatus, // временное решение
		},
		"primary_category_ref.title": {
			i.Event.Object.SetAnyTitle, // временное решение
		},
		"source":  {i.SetAnySource},
		"system":  {i.SetAnySystem},
		"service": {i.SetAnyService},
		"summary": {i.SetAnySummary},
		"_source": {i.SetAnyUnderlineSource},
		"created": {
			i.SetAnyCreated,
			i.Event.SetAnyStartDate,        // временное решение
			i.Event.Object.SetAnyCreatedAt, // временное решение
		},
		"updated":  {i.SetAnyUpdated},
		"fp_type":  {i.SetAnyFpType},
		"assignee": {i.SetAnyAssignee},
		"priority": {
			i.SetAnyPriority,
			i.Event.Object.SetAnySeverity, // временное решение
		},
		"mitre_cov":   {i.SetAnyMitreCov},
		"tenant_id":   {i.SetAnyTenantId},
		"timestamp":   {i.SetAnyTimestamp},
		"issue_type":  {i.SetAnyIssueType},
		"gossopka_id": {i.SetAnyGossopkaId},
		"external_id": {i.SetAnyExternalId},
		"attack_type": {i.SetAnyAttackType},
		"description": {
			i.SetAnyDescription,
			i.Event.Object.SetAnyDescription,
		},
		"updated_all":                  {i.SetAnyUpdatedAll},
		"fake_prefix":                  {i.SetAnyFakePrefix},
		"gossopka_key":                 {i.SetAnyGossopkaKey},
		"usual_prefix":                 {i.SetAnyUsualPrefix},
		"fake_as_path":                 {i.SetAnyFakeAsPath},
		"platform_url":                 {i.SetAnyPlatformUrl},
		"usual_as_path":                {i.SetAnyUsualAsPath},
		"looking_glass":                {i.SetAnyLookingGlass},
		"gti_send_time":                {i.SetAnyGtiSendTime},
		"response_team":                {i.SetAnyResponseTeam},
		"resolutiondate":               {i.SetAnyResolutionDate},
		"detection_date":               {i.SetAnyDetectionDate},
		"gossopka_errors":              {i.SetAnyGossopkaErrors},
		"spam_recipients":              {i.SetAnySpamRecipients},
		"resolution_name":              {i.SetAnyResolutionName},
		"show_gti_button":              {i.SetAnyShowGtiButton},
		"recommendations":              {i.SetAnyRecommendations},
		"affected_service":             {i.SetAnyAffectedService},
		"primary_category":             {i.SetAnyPrimaryCategory},
		"gossopka_key_link":            {i.SetAnyGossopkaKeyLink},
		"gossopka_send_time":           {i.SetAnyGossopkaSendTime},
		"status_description":           {i.SetAnyStatusDescription},
		"resolution_detailed":          {i.SetAnyResolutionDetailed},
		"creator_displayName":          {i.SetAnyCreatorDisplayName},
		"assignee_displayName":         {i.SetAnyAssigneeDisplayName},
		"customer_star_rating":         {i.SetAnyCustomerStarRating},
		"reporter_displayName":         {i.SetAnyReporterDisplayName},
		"rendered_description":         {i.SetAnyRenderedDescription},
		"show_gossopka_button":         {i.SetAnyShowGossopkaButton},
		"reporter_emailAddress":        {i.SetAnyReporterEmailAddress},
		"is_visible_for_customer":      {i.SetAnyIsVisibleForCustomer},
		"cancel_gossopka_send_button":  {i.SetAnyCancelGossopkaSendButton},
		"customer_star_rating_comment": {i.SetAnyCustomerStarRatingComment},
		"first_sent_notification_time": {i.SetAnyFirstSentNotificationTime},
		//ниже работа со срезам содержащими простые типы
		"keyfield":                 {i.SetAnyKeyFieldElement},
		"activity_detected":        {i.SetAnyActivityDetectedElement},
		"secondary_category":       {i.SetAnySecondaryCategoryElement},
		"platform_hostname":        {i.SetAnyPlatformHostnameElement},
		"detection_rules":          {i.SetAnyDetectionRulesElement},
		"parsed_activity_detected": {i.SetAnyParsedActivityDetectedElement},
		"attachments":              {i.SetAnyAttachmentsElement},
		"emls":                     {i.SetAnyEmlsElement},
		"slas":                     {i.SetAnySlasElement},
		"badges":                   {i.SetAnyBadgesElement},
		"watchers_id":              {i.SetAnyWatchersIdElement},
	}
}
