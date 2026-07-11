// Command dlt-sms registers an India TRAI DLT template (required before any SMS
// send) and checks a number against the national DND registry.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	qn "github.com/qeetgroup/qeet-notify-go"
)

func main() {
	client := qn.New(qn.Config{APIKey: os.Getenv("QEETNOTIFY_API_KEY"), BaseURL: os.Getenv("QEETNOTIFY_BASE_URL")})
	ctx := context.Background()

	id, err := client.DLT.Register(ctx, qn.RegisterDLTTemplateInput{
		Carrier:       "jio",
		TemplateIDExt: "1707160000000000000",
		TemplateName:  "otp_login",
		Category:      "transactional",
		BodyRegex:     `Your OTP is \d{6}`,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("registered DLT template", id, "(status: pending approval)")

	onDND, err := client.NDNC.Check(ctx, "+919812345678", "promotional")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("number on DND list:", onDND)
}
