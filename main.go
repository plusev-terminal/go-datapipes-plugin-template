package main

import (
	"fmt"

	"github.com/plusev-terminal/go-plugin-common/datapipe"
	dt "github.com/plusev-terminal/go-plugin-common/datapipe/types"
	m "github.com/plusev-terminal/go-plugin-common/meta"
	"github.com/plusev-terminal/go-plugin-common/plugin"
	"github.com/plusev-terminal/go-plugin-common/trading"
	"github.com/plusev-terminal/go-plugin-common/utils"
)

// ============================================================================
// Plugin Implementation
// ============================================================================

// MyStrategyPlugin implements the DataPipePlugin interface
// Note: Plugins are stateless - each command call is independent
type MyStrategyPlugin struct {
	config *plugin.ConfigStore
}

// GetMeta returns the plugin metadata
func (p *MyStrategyPlugin) GetMeta() m.Meta {
	return m.Meta{
		PluginID:    "my-strategy-node",                      // TODO: Unique plugin ID
		Name:        "My Strategy Node",                      // TODO: Plugin display name
		AppID:       "datapipes",                             // Must be "datapipes" for datapipe plugins
		Category:    "Strategies",                            // Strategies, Indicators, Filters, Utilities
		Description: "Example strategy node for DataPipes",   // TODO: Description
		Author:      "Your Name",                             // TODO: Your name
		Version:     "1.0.0",                                 // TODO: Version
		Repository:  "https://github.com/yourname/my-plugin", // TODO: Repo URL
		Tags:        []string{"strategy", "trading"},         // TODO: Tags
		Contacts: []m.AuthorContact{
			{Kind: "email", Value: "you@example.com"}, // TODO: Contact info
		},
		Resources: m.ResourceAccess{
			// TODO: Add any resources your plugin needs
			// AllowedNetworkTargets: []m.NetworkTargetRule{
			// 	{Pattern: "https://api.example.com/*"},
			// },
			StdoutAccess: false,
			StderrAccess: false,
		},
	}
}

// GetConfigFields returns the configuration fields needed by this plugin
func (p *MyStrategyPlugin) GetConfigFields() []plugin.ConfigField {
	return []plugin.ConfigField{
		// TODO: Define configuration fields for your plugin
		{
			Label:       "Fast MA Period",
			Name:        "fast_period",
			Type:        "number",
			Required:    true,
			Default:     10,
			Description: "Fast moving average period",
			Options: map[string]any{
				"min": 1,
				"max": 100,
			},
		},
		{
			Label:       "Slow MA Period",
			Name:        "slow_period",
			Type:        "number",
			Required:    true,
			Default:     20,
			Description: "Slow moving average period",
			Options: map[string]any{
				"min": 1,
				"max": 200,
			},
		},
	}
}

// GetGuiDefinition returns the GUI definition for the plugin configuration
// Return nil to use default rendering from ConfigFields
func (p *MyStrategyPlugin) GetGuiDefinition() *dt.GuiDefinition {
	// You can customize the UI here or return nil for default rendering
	return &dt.GuiDefinition{
		Controls: []dt.GuiControl{
			{
				Label: "Fast MA Period",
				Name:  "fast_period",
				Type:  "number",
				Options: map[string]any{
					"min": 1,
					"max": 100,
				},
			},
			{
				Label: "Slow MA Period",
				Name:  "slow_period",
				Type:  "number",
				Options: map[string]any{
					"min": 1,
					"max": 200,
				},
			},
		},
	}
}

// OnInit is called when the plugin is initialized with user configuration
func (p *MyStrategyPlugin) OnInit(config *plugin.ConfigStore) error {
	p.config = config

	// TODO: Validate configuration if needed
	fastPeriod := config.GetNumber("fast_period")
	slowPeriod := config.GetNumber("slow_period")

	if fastPeriod >= slowPeriod {
		return fmt.Errorf("fast_period must be less than slow_period")
	}

	// Note: Plugins are stateless between Process() calls
	// Any initialization here applies only to config validation

	return nil
}

// RegisterCommands registers all command handlers
func (p *MyStrategyPlugin) RegisterCommands(router *plugin.CommandRouter) {
	router.Register(datapipe.CMD_PROCESS, p.handleProcess)
	router.Register(datapipe.CMD_GET_CONNECTIONS, p.handleGetConnections)
}

// ============================================================================
// Command Handlers
// ============================================================================

func (p *MyStrategyPlugin) handleGetConnections(_ map[string]any) plugin.Response {
	// Get active connections

	return plugin.SuccessResponse(dt.Connections{
		Inputs: []dt.NodePort{
			// TODO: Define input ports and their accepted data types
			{
				Name:      "ohlcv",
				DataTypes: []dt.DataType{dt.DataTypeOHLCVRecord},
			},
		},
		Outputs: []dt.NodePort{
			// TODO: Define output ports and their data types
			{
				Name:      "signal",
				DataTypes: []dt.DataType{dt.DataTypeSignal},
			},
		},
	})
}

// handleProcess is the main processing function called when data flows through the node
func (p *MyStrategyPlugin) handleProcess(params map[string]any) plugin.Response {
	// Get configuration values
	fastPeriod := p.config.GetNumber("fast_period")
	slowPeriod := p.config.GetNumber("slow_period")

	// Get input data from params (keyed by port name)
	inputs, ok := params["inputs"].(map[string]any)
	if !ok {
		return plugin.ErrorResponseMsg("missing inputs parameter")
	}

	// Get input data from the "ohlcv" port
	ohlcvRawData, ok := inputs["ohlcv"]
	if !ok {
		return plugin.ErrorResponseMsg("missing ohlcv input data")
	}

	// Convert input data to OHLCVRecord
	ohlcvMap, ok := ohlcvRawData.(map[string]any)
	if !ok {
		return plugin.ErrorResponseMsg("invalid ohlcv data format")
	}

	var ohlcv trading.OHLCVRecord
	utils.MapToStruct(ohlcvMap, &ohlcv)

	// TODO: Implement your strategy logic here
	// Note: Plugin is stateless - only use data from params and p.config
	// For stateful indicators, the calling pipeline should manage state

	// Example: Simple threshold check (stateless logic)
	var signalType string
	var signalStrength float64

	if fastPeriod < slowPeriod {
		// Bullish crossover example
		signalType = "buy"
		signalStrength = 0.8
	} else {
		// No signal
		signalType = "neutral"
		signalStrength = 0.0
	}

	// Create output signal
	signal := dt.Signal{
		Type:      signalType,
		Strength:  signalStrength,
		Timestamp: ohlcv.Timestamp,
		Message:   "Example signal",
	}

	// Return success response with output data (keyed by output port name)
	return plugin.SuccessResponse(map[string]any{
		"signal": signal.ToMap(),
	})
}

func (p *MyStrategyPlugin) GetRateLimits() []plugin.RateLimit {
	// No rate limits needed for this plugin
	return []plugin.RateLimit{}
}

// OnShutdown is called when the plugin is being shut down
func (p *MyStrategyPlugin) OnShutdown() error {
	// TODO: Cleanup resources
	return nil
}

// ============================================================================
// Main - Register the plugin
// ============================================================================

func init() {
	// Register the plugin - this generates all WASM exports automatically
	// IMPORTANT: Must be in init(), not main(), so it runs before WASM exports are called
	plugin.RegisterPlugin(&MyStrategyPlugin{})
}

func main() {
	// Required for WASM, but can be empty
}
