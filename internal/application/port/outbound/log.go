package outbound

import "github.com/pt9912/pg-change-feed/internal/application/port/logport"

// LogPort und NoopLog sind Aliase auf `logport`: Driving Adapter importieren
// jenes Paket, Driven Adapter, Use Cases und Bootstrap dieses (`ADR-0166`).
type LogPort = logport.LogPort

var NoopLog = logport.NoopLog
