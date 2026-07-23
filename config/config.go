package config

import "github.com/zeromicro/go-zero/rest"

type MongoConf struct {
	URI      string `json:",default=mongodb://127.0.0.1:27017"`
	Database string `json:",default=yapi"`
}

type YapiConf struct {
	RegisterEnabled    bool   `json:",default=true"`
	LDAPEnabled        bool   `json:",default=false"`
	ScriptEnable       bool   `json:",default=false"`
	SequenceStep       int64  `json:",default=1"`
	DefaultUserEnabled bool   `json:",default=false"`
	DefaultUsername    string `json:",optional"`
	DefaultPassword    string `json:",optional"`
}

type MCPConf struct {
	Enabled        bool     `json:",default=false"`
	AuthEnabled    bool     `json:",default=false"`
	Path           string   `json:",default=/mcp"`
	AllowedOrigins []string `json:",optional"`
}

type Config struct {
	rest.RestConf
	Mongo MongoConf
	Yapi  YapiConf
	MCP   MCPConf
}
