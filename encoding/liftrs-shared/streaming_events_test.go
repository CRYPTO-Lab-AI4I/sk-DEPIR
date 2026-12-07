package liftrs

import (
	"encoding/json"
	"os"
	"time"
)

func streamTileEvent(phase, event string, done, total uint64, unit string, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["utc"], fields["phase"], fields["event"] = time.Now().UTC().Format(time.RFC3339Nano), phase, event
	fields["completed"], fields["total"], fields["unit"] = done, total, unit
	_ = json.NewEncoder(os.Stdout).Encode(fields)
}
