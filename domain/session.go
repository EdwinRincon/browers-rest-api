package domain

import "time"

// SessionDuration is how long a login lasts. It covers a whole match, so that nobody has to log
// in again while running one. Changes to the accounts need a more recent login.
const SessionDuration = 2 * time.Hour
