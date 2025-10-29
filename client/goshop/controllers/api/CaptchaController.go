	package api

	import (
		"context"
		"github.com/gin-gonic/gin"
		"github.com/prometheus/common/log"
		"goshop/models"
		pbCaptcha "goshop/proto/captcha"
		"net/http"
	)

	type CatpchaController struct {
	}

	//获取验证码的接口(调用验证码微服务操作)
	func (con CatpchaController) MakeCaptcha(c *gin.Context) {
		// Create client: 这里的服务名称需要和服务端注册的名称一致
		captchaClient := pbCaptcha.NewCaptchaService("captcha", models.CaptchaClient)
		// Call service: 创建连接captcha微服务的连接,并传递参数,
		//该方法最终是请求server端handler中的captcha.go中的MakeCaptcha方法
		rsp, err := captchaClient.MakeCaptcha(context.Background(), &pbCaptcha.MakeCaptchaRequest{
			Height:     100,  //验证码高度
			Width:     200,  //验证码宽度
			Length:     4,  //验证码长度
		})
		//判断是否获取成功
		if err != nil {
			log.Fatal(err)
		}
		//记录log
		log.Info(rsp)
		//返回
		c.JSON(http.StatusOK, gin.H{
			"captchaId": rsp.Id,
			"B64s": rsp.B64S,
		})
	}

	//校验验证码接口
	func (con CatpchaController) VerifyCaptcha(c *gin.Context) {
		//获取请求参数
		verifyId := c.PostForm("verifyId")
		verifyValue := c.PostForm("verifyValue")

		// Create client: 这里的服务名称需要和服务端注册的名称一致
		captchaClient := pbCaptcha.NewCaptchaService("captcha", models.CaptchaClient)
		// Call service: 创建连接captcha微服务的连接,并传递参数,
		//该方法最终是请求server端handler中的captcha.go中的VerifyCaptcha方法
		rsp, err := captchaClient.VerifyCaptcha(context.Background(), &pbCaptcha.VerifyCaptchaRequest{
			Id:     verifyId,  //验证码Id
			VerifyValue:     verifyValue,  //验证码
		})
		//判断是否获取成功
		if err != nil {
			log.Fatal(err)
		}
		//记录log
		log.Info(rsp)
		//返回
		if rsp.VerifyResult == true {  // 说明验证通过
			c.JSON(http.StatusOK, gin.H{
				"message": "验证验证码成功",
				"success": true,
			})
		} else {
			c.JSON(http.StatusOK, gin.H{
				"message": "验证验证码失败",
				"success": false,
			})
		}
	}
