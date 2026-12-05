package registry

import (
	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/lang/csharp"
	"github.com/metruzanca/advent/internal/lang/gleam"
	"github.com/metruzanca/advent/internal/lang/golang"
	"github.com/metruzanca/advent/internal/lang/javascript"
	"github.com/metruzanca/advent/internal/lang/python"
	"github.com/metruzanca/advent/internal/lang/scala"
)

func All() map[string]lang.Adapter {
	adapters := []lang.Adapter{
		golang.New(),
		gleam.New(),
		javascript.New(),
		csharp.New(),
		python.New(),
		scala.New(),
	}
	out := make(map[string]lang.Adapter, len(adapters))
	for _, adapter := range adapters {
		out[adapter.Name()] = adapter
	}
	return out
}
