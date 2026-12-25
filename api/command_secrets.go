package api

import (
	"encoding/json"
	"errors"

	db "github.com/mhdna/kashi/db/sqlc"
)

// commandSecretKeys are the payload keys a till needs once and nobody may read
// back. The database keeps them only while the command waits: the SQL function
// without_command_secrets (migration 273, same keys) sets them to null when the
// command finishes or is cancelled, and no answer to a browser carries them.
var commandSecretKeys = []string{
	"pin", "admin_password", "attendance_approver_password", "akuvox_password", "akuvox_panel_password",
}

var errCommandSecretGone = errors.New("this command carried a PIN or password, which kashi doesn't keep: set it again instead of retrying")

// withoutCommandSecrets is the payload with every secret set to null. The key
// stays, so the audit trail still says a PIN or password was changed.
func withoutCommandSecrets(payload json.RawMessage) json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(payload, &fields) != nil {
		return payload
	}
	changed := false
	for _, key := range commandSecretKeys {
		if _, ok := fields[key]; ok {
			fields[key], changed = json.RawMessage("null"), true
		}
	}
	if !changed {
		return payload
	}
	out, err := json.Marshal(fields)
	if err != nil {
		return json.RawMessage("{}")
	}
	return out
}

// commandSecretsCleared reports whether a finished command's secret is gone, so
// sending it again would do nothing (or half of what it says).
func commandSecretsCleared(payload json.RawMessage) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(payload, &fields) != nil {
		return false
	}
	for _, key := range commandSecretKeys {
		if value, ok := fields[key]; ok && string(value) == "null" {
			return true
		}
	}
	return false
}

func publicCommand(c db.BranchCommand) db.BranchCommand {
	c.Payload = withoutCommandSecrets(c.Payload)
	return c
}

func publicCommands(commands []db.BranchCommand) []db.BranchCommand {
	out := make([]db.BranchCommand, len(commands))
	for i, c := range commands {
		out[i] = publicCommand(c)
	}
	return out
}
