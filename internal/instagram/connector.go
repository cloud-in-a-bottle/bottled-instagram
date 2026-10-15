// Package instagram is what's specific to Instagram: mautrix-meta's Instagram connector and its settings, and the
// UI's branding.
package instagram

import (
	"fmt"

	"go.mau.fi/mautrix-meta/pkg/igconnector"
	"gopkg.in/yaml.v3"
	"maunium.net/go/mautrix/bridgev2/bridgeconfig"

	"github.com/cloud-in-a-bottle/bottled-bridge-core/bridge"
)

// DBOwner marks the bridge database as this app's, so it isn't mistaken for another program's.
const DBOwner = "bottled-instagram"

// This only bounds what the bridge will download; Instagram's own limits are far lower.
const maxFileSize = 512 * 1024 * 1024

// Options sets up the bridge with mautrix-meta's Instagram connector.
func Options() (bridge.Options, error) {
	ig := &igconnector.IGConnector{}
	if err := yaml.Unmarshal([]byte(igconnector.ExampleConfig), &ig.Config); err != nil {
		return bridge.Options{}, fmt.Errorf("failed to load connector defaults: %w", err)
	}
	// Instagram is quicker than Facebook to challenge or block accounts it thinks are automated, so this stays at the
	// connector's quietest settings: only the first page of the inbox when connecting (no paging through older
	// chats), and no fetching of reels and stories shared in old messages.
	ig.Config.ThreadBackfill.BatchCount = 0
	ig.Config.DisableXMABackfill = true
	return bridge.Options{
		Connector:   ig,
		DBOwner:     DBOwner,
		MaxFileSize: maxFileSize,
		Configure:   configure,
	}, nil
}

// configure keeps history fetching to what opening a chat in the Instagram app does: a few recent messages when a
// chat first appears, and older ones a page at a time when you ask for them (bridge.Service.LoadOlder), never in the
// background.
func configure(cfg *bridgeconfig.BridgeConfig) {
	cfg.Backfill.MaxInitialMessages = 10
	cfg.Backfill.MaxCatchupMessages = 100
	cfg.Backfill.Queue.Enabled = false
	// The page size for LoadOlder.
	cfg.Backfill.Queue.BatchSize = 20
}
