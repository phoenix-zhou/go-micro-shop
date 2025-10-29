package main

import (
	"captcha/handler"
	pb "captcha/proto/captcha"
	"go-micro.dev/v4"
	"go-micro.dev/v4/logger"
	"github.com/go-micro/plugins/v4/registry/consul"
	"captcha/models"
)

var (
	service = "captcha"
	version = "latest"
)

func main() {
	//读取.ini里面的配置
	addr := models.Config.Section("consul").Key("addr").String()
	//集成consul
	consulReg := consul.NewRegistry()
	// Create service
	srv := micro.NewService(
		micro.Address(addr),  //指定微服务的ip:  选择注册服务器地址,也可以不配置,默认为本机,也可以选择consul集群中的client
		micro.Name(service),
		micro.Version(version),
		//注册consul
		micro.Registry(consulReg),
	)
	srv.Init(
		micro.Name(service),
		micro.Version(version),
	)

	// Register handler
	if err := pb.RegisterCaptchaHandler(srv.Server(), new(handler.Captcha)); err != nil {
		logger.Fatal(err)
	}
	// Run service
	if err := srv.Run(); err != nil {
		logger.Fatal(err)
	}
}