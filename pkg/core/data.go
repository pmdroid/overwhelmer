package core

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"github.com/pmdroid/overwhelmer/pkg/config"
	"os"
)

type DataFormat int

const (
	FormatJSON DataFormat = iota
	FormatXML
	FormatRaw
)

func (df DataFormat) String() string {
	switch df {
	case FormatJSON:
		return "json"
	case FormatXML:
		return "xml"
	case FormatRaw:
		return "raw"
	default:
		return "unknown"
	}
}

type DataProcessor struct {
	format DataFormat
	data   []byte
}

func NewProcessor(dataConfig config.DataConfig) (*DataProcessor, error) {
	data, err := os.ReadFile(dataConfig.Source)
	if err != nil {
		return nil, fmt.Errorf("failed to read data source %s: %w", dataConfig.Source, err)
	}

	var dataFormat DataFormat
	switch dataConfig.Format {
	case "json":
		dataFormat = FormatJSON
	case "xml":
		dataFormat = FormatXML
	case "raw":
		dataFormat = FormatRaw
	case "sql":
		dataFormat = FormatRaw
	default:
		return nil, fmt.Errorf("unsupported data format: %s", dataConfig.Format)
	}

	processor := &DataProcessor{
		format: dataFormat,
	}

	if err := processor.parse(data); err != nil {
		return nil, fmt.Errorf("failed to parse data: %w", err)
	}

	return processor, nil
}

func (dp *DataProcessor) parse(input []byte) error {
	switch dp.format {
	case FormatJSON:
		return dp.parseJSON(input)
	case FormatXML:
		return dp.parseXML(input)
	case FormatRaw:
		return dp.parseRaw(input)
	default:
		return fmt.Errorf("unsupported format: %s", dp.format.String())
	}
}

func (dp *DataProcessor) parseJSON(input []byte) error {
	var data json.RawMessage
	if err := json.Unmarshal(input, &data); err != nil {
		return fmt.Errorf("failed to parse JSON object: %w", err)
	}

	dp.data = input
	return nil
}

func (dp *DataProcessor) parseXML(input []byte) error {
	var temp interface{}
	if err := xml.Unmarshal(input, &temp); err != nil {
		return fmt.Errorf("invalid XML data: %w", err)
	}

	dp.data = input
	return nil
}

func (dp *DataProcessor) parseRaw(input []byte) error {
	dp.data = input
	return nil
}

func (dp *DataProcessor) GetData() []byte {
	return dp.data
}

func (dp *DataProcessor) Validate() error {
	if len(dp.data) == 0 {
		return fmt.Errorf("no data available")
	}

	return nil
}
