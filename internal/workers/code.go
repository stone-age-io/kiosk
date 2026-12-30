package workers

import (
	"fmt"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"github.com/stone-age-io/kit/codes"
)

// setCode gives a new worker their code: the one that was typed, or a generated
// XXX-XXX when it is blank. A typed code follows the same character rules as a
// Thing's, because it is also a KV key.
//
// The unique index on code is case-sensitive, so the check that ignores case is
// here. The index still catches two identical codes saved at the same moment.
func setCode(app core.App, rec *core.Record) error {
	taken := func(code string) (bool, error) {
		n, err := app.CountRecords("users", dbx.NewExp("lower(code) = lower({:c})", dbx.Params{"c": code}))
		return n > 0, err
	}
	code := strings.TrimSpace(rec.GetString("code"))
	if code == "" {
		generated, err := codes.New("", taken)
		if err != nil {
			return fmt.Errorf("generate a worker code: %w", err)
		}
		rec.Set("code", generated)
		return nil
	}
	if !codes.Valid(code) {
		return router.NewBadRequestError(CodeInvalidMessage, nil)
	}
	used, err := taken(code)
	if err != nil {
		return fmt.Errorf("look for a worker with code %q: %w", code, err)
	}
	if used {
		return router.NewBadRequestError(fmt.Sprintf("Another worker already has the code %s. Upper and lower case count as the same.", code), nil)
	}
	rec.Set("code", code)
	return nil
}

// CodeInvalidMessage is what an admin reads when a typed code is refused.
const CodeInvalidMessage = "A worker code can hold letters, digits, - and _, must start with a letter or digit, and can be up to 63 characters."

// codeFrozenMessage is what an admin reads when they try to change a code.
const codeFrozenMessage = "A worker's code can't change, because past transactions and events use it. Put an employee number in External ID."
