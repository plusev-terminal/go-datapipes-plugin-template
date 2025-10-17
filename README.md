# DataPipe Plugin Template

Minimal template for creating DataPipe plugin nodes for PlusEV Terminal.

## What is a DataPipe Plugin?

DataPipe plugins are visual nodes in the DataPipes pipeline builder. They process data flowing through the pipeline - receiving inputs from connected nodes, processing them, and outputting results to other nodes.

Common use cases:
- **Strategies**: Generate trading signals from OHLCV data
- **Indicators**: Calculate technical indicators (MA, RSI, MACD, etc.)
- **Filters**: Filter data based on criteria
- **Transformers**: Transform data formats
- **Utilities**: Custom data processing logic

## Quick Start

1. **Clone this template**
   ```bash
   cp -r go-datapipes-plugin-template my-strategy-plugin
   cd my-strategy-plugin
   ```

2. **Update metadata** in `main.go`:
   ```go
   PluginID:    "my-strategy-node",
   Name:        "My Strategy Node",
   Category:    "Strategies",
   Description: "My awesome strategy",
   Author:      "Your Name",
   ```

3. **Define inputs/outputs**:
   ```go
   Inputs: []dt.NodePort{
       {Name: "ohlcv", DataTypes: []dt.DataType{dt.DataTypeOHLCVRecord}},
   },
   Outputs: []dt.NodePort{
       {Name: "signal", DataTypes: []dt.DataType{dt.DataTypeSignal}},
   },
   ```

4. **Add configuration fields** (optional):
   ```go
   GetConfigFields() []dt.ConfigField {
       return []dt.ConfigField{
           {
               Label:    "Period",
               Name:     "period",
               Type:     "number",
               Required: true,
               Default:  14,
           },
       }
   }
   ```

5. **Implement processing logic**:
   ```go
   func (p *MyStrategyPlugin) Process(req dt.ProcessRequest) dt.ProcessResponse {
       // Get config
       period := p.config.GetNumber("period")
       
       // Get input data
       ohlcvData := req.Input["ohlcv"]
       
       // Process & return output
       return datapipe.SuccessResponse(map[string]any{
           "signal": mySignal.ToMap(),
       })
   }
   ```

6. **Build**
   ```bash
   ./build.sh
   ```

7. **Install in PlusEV**
   - Open DataPipes app
   - Go to Plugins tab
   - Upload `plugin.wasm`
   - Your node appears in the editor palette!

## File Structure

```
my-datapipe-plugin/
├── main.go      # Plugin implementation
├── go.mod       # Go module file
├── build.sh     # Build script
└── README.md    # This file
```

## Plugin Interface

### Required Methods

```go
type DataPipePlugin interface {
    GetMeta() DataPipeMeta                      // Metadata, inputs, outputs
    GetConfigFields() []ConfigField             // Configuration fields
    GetGuiDefinition() *GuiDefinition           // UI controls (or nil)
    OnInit(config *ConfigStore) error           // Initialize plugin
    OnShutdown() error                          // Cleanup resources
    Process(req ProcessRequest) ProcessResponse // Process data
}
```

### Data Types

Standard data types for ports:
- `DataTypeOHLCVRecord` - Candlestick/OHLCV data
- `DataTypeSignal` - Trading signals
- `DataTypeStartSignal` - Pipeline start trigger

### Configuration

Access config values in `Process()`:

```go
// Numeric
period := p.config.GetNumber("period")
period := p.config.GetNumberOr("period", 14) // with default

// String
apiKey := p.config.GetString("api_key")
apiKey := p.config.GetStringOr("api_key", "default")

// Boolean
enabled := p.config.GetBool("enabled")

// Check if exists
if p.config.Has("optional_field") {
    // ...
}
```

### Response Helpers

```go
// Success
return datapipe.SuccessResponse(map[string]any{
    "output_port": data,
})

// Error
return datapipe.ErrorResponse(err)
return datapipe.ErrorResponseMsg("Something went wrong")
```

## Examples

### Simple Indicator

```go
func (p *MyIndicator) Process(req dt.ProcessRequest) dt.ProcessResponse {
    // Get OHLCV input
    ohlcvMap := req.Input["ohlcv"].(map[string]any)
    var ohlcv dt.OHLCVRecord
    ohlcv.FromMap(ohlcvMap)
    
    // Calculate indicator
    value := calculateMyIndicator(ohlcv.Close)
    
    // Return output
    return datapipe.SuccessResponse(map[string]any{
        "value": value,
    })
}
```

### Stateless Processing

**Important**: DataPipe plugins are stateless. Each `Process()` call is independent.

```go
func (p *MyIndicator) Process(req dt.ProcessRequest) dt.ProcessResponse {
    ohlcvMap := req.Input["ohlcv"].(map[string]any)
    var ohlcv dt.OHLCVRecord
    ohlcv.FromMap(ohlcvMap)
    
    // Access configuration (set during OnInit)
    threshold := p.config.GetNumber("threshold")
    
    // Perform stateless calculations only
    if ohlcv.Close > threshold {
        signal := dt.Signal{
            Type:      "buy",
            Strength:  0.8,
            Timestamp: ohlcv.Timestamp,
        }
        
        return datapipe.SuccessResponse(map[string]any{
            "signal": signal.ToMap(),
        })
    }
    
    return datapipe.SuccessResponse(map[string]any{
        "signal": nil,
    })
}
```

For stateful indicators (MA, RSI, etc.), state should be managed by:
- The calling pipeline (accumulating data before sending to plugin)
- Separate state management nodes
- External storage (if plugin has filesystem access)

## Building

```bash
# Build WASM plugin
./build.sh

# Output: plugin.wasm
```

## Installation

1. Open PlusEV Terminal
2. Navigate to **DataPipes** app
3. Click **Plugins** tab
4. Click **Upload Plugin**
5. Select `plugin.wasm`
6. Plugin appears in editor under its category

## Usage in DataPipes

1. Open or create a pipeline blueprint
2. Find your plugin in the node palette (left panel)
3. Drag it onto the canvas
4. Configure it in the properties panel
5. Connect inputs/outputs to other nodes
6. Run the pipeline!

## Categories

Choose the appropriate category for your plugin:
- **Strategies** - Trading strategy nodes
- **Indicators** - Technical indicators
- **Filters** - Data filtering nodes
- **Transformers** - Data transformation
- **Utilities** - Other utilities

## Important: Plugins are Stateless

DataPipe plugins are **stateless** - each `Process()` call is independent:

- ❌ Cannot store data between `Process()` calls (no persistent state)
- ❌ Cannot maintain buffers, counters, or historical data
- ✅ Can access configuration (set once in `OnInit()`)
- ✅ Can perform calculations on current input data
- ✅ Can make HTTP requests (if permitted)

For stateful indicators:
- Let the pipeline accumulate data before calling your plugin
- Use external storage (database, filesystem if permitted)
- Design nodes to be stateless transformations

## Tips

1. **Always use `init()`** - Call `RegisterPlugin()` in `init()`, never in `main()`
2. **Validate config** - Return errors from `OnInit()` for invalid configuration
3. **Handle errors** - Return `ErrorResponse()` instead of panicking
4. **Type assertions** - Always check `ok` when type asserting input data
5. **Stateless design** - Only use data from `req.Input` and `p.config`
6. **Test locally** - Build and test before uploading

## Comparison with DataSource Plugins

| Feature | DataSource | DataPipe |
|---------|-----------|----------|
| Purpose | Fetch external data | Process pipeline data |
| Interface | Command-based | Data flow processing |
| When runs | On command calls | On data flow events |
| Inputs | Command params | Connected node outputs |
| Outputs | Command responses | To connected nodes |

## Resources

- [go-plugin-common/datapipe](../go-plugin-common/datapipe/README.md) - Package documentation
- [DataPipes Technical Docs](../terminal/frontend/src/apps/datapipes/README.md) - Architecture details
- [Extism PDK](https://extism.org/docs/concepts/pdk) - WASM plugin SDK

## Support

- GitHub Issues: https://github.com/plusev-terminal/plusev/issues
- Email: support@plusev.io
