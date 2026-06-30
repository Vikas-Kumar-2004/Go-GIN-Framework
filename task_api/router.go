
	otpSvc := service.NewOTPService()
	otpH := httpDelivery.NewOTPHandler(otpSvc)


	api.POST("/auth/send-otp", ginmw.AuthRateLimit(), ginmw.LimitBodyAuth(), otpH.SendOTP)
		api.POST("/auth/verify-otp", ginmw.AuthRateLimit(), ginmw.LimitBodyAuth(), otpH.VerifyOTP)
	