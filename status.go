package status

//////
// Const, vars, and types.
//////

// Name of the entity.
const Name = "status"

// Status is the status of something.
type Status string

const (
	None Status = "none"

	// Enabled indicates that a configuration is turned on.
	Enabled  Status = "enabled"
	Disabled Status = "disabled"

	// Active indicates an item is active.
	Active   Status = "active"
	Hidden   Status = "hidden"
	Inactive Status = "inactive"

	// Counted indicates that a count was completed.
	Counted   Status = "counted"
	Created   Status = "created"
	Deleted   Status = "deleted"
	Listed    Status = "listed"
	Retrieved Status = "retrieved"
	Updated   Status = "updated"

	// Canceled indicates that an operation was called off.
	Canceled    Status = "canceled"
	Completed   Status = "completed"
	Done        Status = "done"
	Failed      Status = "failed"
	Initialized Status = "initialized"
	Paused      Status = "paused"
	Runnning    Status = "running"
	Stopped     Status = "stopped"

	// Emitted indicates that a message was emitted.
	Emitted    Status = "emitted"
	Notified   Status = "notified"
	Published  Status = "published"
	Received   Status = "received"
	Subscribed Status = "subscribed"

	// Retried indicates that an operation was attempted again.
	Retried   Status = "retried"
	Succeeded Status = "succeeded"
	Total     Status = "total"

	// Invalid indicates that an input or state is invalid.
	Invalid  Status = "invalid"
	Missing  Status = "missed"
	NotFound Status = "not found"
	Required Status = "required"

	// Connected indicates that a connection is established.
	Connected    Status = "connected"
	Disconnected Status = "disconnected"
	Offline      Status = "offline"
	Online       Status = "online"

	// Instantiated indicates that an instance has been created.
	Instantiated   Status = "instantiated"
	Setup          Status = "setup"
	Uninstantiated Status = "not instantiated"

	// Converted indicates that data conversion completed.
	Converted   Status = "converted"
	Exported    Status = "exported"
	Extracted   Status = "extracted"
	Finished    Status = "finished"
	Imported    Status = "imported"
	Interrupted Status = "interrupted"
	Loaded      Status = "loaded"
	Processed   Status = "processed"
	Started     Status = "started"
	Transformed Status = "transformed"

	// Authenticated indicates that an identity was verified.
	Authenticated   Status = "authenticated"
	Authentication  Status = "authentication"
	Authorization   Status = "authorization"
	Authorized      Status = "authorized"
	Unauthenticated Status = "unauthenticated"
	Unauthorized    Status = "unauthorized"

	// Approved indicates that approval was granted.
	Approved Status = "approved"
	Denied   Status = "denied"
	Granted  Status = "granted"
	Rejected Status = "rejected"
	Revoked  Status = "revoked"
	Verified Status = "verified"
	Waiting  Status = "waiting"
)

//////
// Methods.
//////

// String returns the status text.
func (s Status) String() string {
	return string(s)
}
