/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"fmt"

	"github.com/proxy-wasm/proxy-wasm-go-sdk/proxywasm"
	"github.com/proxy-wasm/proxy-wasm-go-sdk/proxywasm/types"
)

func main() {}

func init() {
	proxywasm.SetVMContext(&vmContext{})
}

type vmContext struct {
	types.DefaultVMContext
}

type pluginContext struct {
	types.DefaultPluginContext
	router *Router
}

type httpContext struct {
	types.DefaultHttpContext
	router *Router
}

func (*vmContext) NewPluginContext(contextID uint32) types.PluginContext {
	return &pluginContext{}
}

func (ctx *pluginContext) OnPluginStart(pluginConfigurationSize int) types.OnPluginStartStatus {
	var rawConfig []byte
	if pluginConfigurationSize > 0 {
		cfgBytes, err := proxywasm.GetPluginConfiguration()
		if err != nil && err != types.ErrorStatusNotFound {
			proxywasm.LogErrorf("failed reading plugin configuration: %v", err)
			return types.OnPluginStartStatusFailed
		}
		rawConfig = cfgBytes
	}

	router, err := LoadRouter(rawConfig)
	if err != nil {
		proxywasm.LogErrorf("failed compiling redirector YAML rules: %v", err)
		return types.OnPluginStartStatusFailed
	}

	ctx.router = router
	return types.OnPluginStartStatusOK
}

func (ctx *pluginContext) NewHttpContext(contextID uint32) types.HttpContext {
	return &httpContext{router: ctx.router}
}

func (ctx *httpContext) OnHttpRequestHeaders(numHeaders int, endOfStream bool) types.Action {
	defer func() {
		if rec := recover(); rec != nil {
			_ = proxywasm.SendHttpResponse(500, [][2]string{{"content-type", "text/plain"}}, []byte(fmt.Sprintf("internal error: %v", rec)), -1)
		}
	}()

	authority, err := proxywasm.GetHttpRequestHeader(":authority")
	if err != nil && err != types.ErrorStatusNotFound {
		panic(err)
	}

	rawPath, err := proxywasm.GetHttpRequestHeader(":path")
	if err != nil && err != types.ErrorStatusNotFound {
		panic(err)
	}
	if rawPath == "" {
		rawPath = "/"
	}

	scheme, err := proxywasm.GetHttpRequestHeader("x-forwarded-proto")
	if err == types.ErrorStatusNotFound || scheme == "" {
		scheme, _ = proxywasm.GetHttpRequestHeader(":scheme")
	}
	if scheme == "" {
		scheme = "http"
	}

	decision := ctx.router.Evaluate(authority, rawPath, scheme)
	switch decision.Kind {
	case ActionRedirect:
		err := proxywasm.SendHttpResponse(
			decision.Status,
			[][2]string{
				{"location", decision.Location},
				{"content-type", "text/html; charset=utf-8"},
				{"cache-control", "no-cache"},
			},
			nil,
			-1,
		)
		if err != nil {
			panic(err)
		}
		return types.ActionPause

	case ActionReply:
		err := proxywasm.SendHttpResponse(
			decision.Status,
			[][2]string{
				{"content-type", decision.ContentType},
			},
			[]byte(decision.Body),
			-1,
		)
		if err != nil {
			panic(err)
		}
		return types.ActionPause

	default:
		return types.ActionContinue
	}
}
