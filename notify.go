package htmx

// defaultNotificationEvent is the HTMX event name the Notify methods fire.
const defaultNotificationEvent = "showMessage"

const (
	notificationKeyLevel   = "level"
	notificationKeyMessage = "message"
)

// Notification level constants for HTMX client-side notifications.
const (
	LevelSuccess NotificationLevel = "success"
	LevelError   NotificationLevel = "error"
	LevelWarning NotificationLevel = "warning"
	LevelInfo    NotificationLevel = "info"
)

// ToastDetail is the JSON payload dispatched via the HX-Trigger header to ask
// the client to show a toast notification. Message is the human text; Kind is a
// short severity label whose vocabulary is owned by the caller (e.g. "ok",
// "err", or "").
type ToastDetail struct {
	Message string `json:"message"`
	Kind    string `json:"kind"`
}

// NotificationLevel represents the severity level of a notification.
type NotificationLevel string

// String returns the string representation of the notification level.
func (l NotificationLevel) String() string { return string(l) }

// NotifySuccess triggers a success notification via HTMX event.
func (resp *Response) NotifySuccess(message string) *Response {
	return resp.triggerNotification(LevelSuccess, message)
}

// NotifyError triggers an error notification via HTMX event.
func (resp *Response) NotifyError(message string) *Response {
	return resp.triggerNotification(LevelError, message)
}

// NotifyWarning triggers a warning notification via HTMX event.
func (resp *Response) NotifyWarning(message string) *Response {
	return resp.triggerNotification(LevelWarning, message)
}

// NotifyInfo triggers an info notification via HTMX event.
func (resp *Response) NotifyInfo(message string) *Response {
	return resp.triggerNotification(LevelInfo, message)
}

func (resp *Response) triggerNotification(level NotificationLevel, message string) *Response {
	return resp.TriggerWithDetail(defaultNotificationEvent, notificationDetail(level, message))
}

func notificationDetail(level NotificationLevel, message string) map[string]string {
	return map[string]string{
		notificationKeyLevel:   string(level),
		notificationKeyMessage: message,
	}
}
