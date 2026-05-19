package main

import (
	"flag"
	"fmt"

	"apimind/api/internal/handler"
	"apimind/api/internal/svc"
	"apimind/config"
	mockruntime "apimind/internal/mock"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/apimind.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	mockruntime.RegisterRoutes(server, mockruntime.NewServer(*ctx.MockServer))
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
