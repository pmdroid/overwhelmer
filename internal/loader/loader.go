package loader

import (
	"github.com/pmdroid/overwhelmer/pkg/core"
	"github.com/pmdroid/overwhelmer/pkg/plugins/http"
	"github.com/pmdroid/overwhelmer/pkg/plugins/kafka"
	"github.com/pmdroid/overwhelmer/pkg/plugins/sql"
)

type PluginLoader interface {
	LoadPlugin(path string) (core.LoadTester, error)
	LoadBuiltins() map[string]core.LoadTester
}

type DefaultPluginLoader struct{}

func NewDefaultPluginLoader() *DefaultPluginLoader {
	return &DefaultPluginLoader{}
}

func (l *DefaultPluginLoader) LoadBuiltins() map[string]core.LoadTester {
	builtins := make(map[string]core.LoadTester)

	httpPlugin := http.NewPlugin()
	builtins[httpPlugin.Name()] = httpPlugin

	kafkaPlugin := kafka.NewPlugin()
	builtins[kafkaPlugin.Name()] = kafkaPlugin

	sqlPlugin := sql.NewPlugin()
	builtins[sqlPlugin.Name()] = sqlPlugin

	return builtins
}
