package validations

import (
	"context"
	"testing"

	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
)

func TestValidateGroupStatus(t *testing.T) {
	const groupID = "120363414218656143@g.us"

	tests := []struct {
		name    string
		request domainSend.GroupStatusRequest
		wantErr bool
	}{
		{name: "text", request: domainSend.GroupStatusRequest{GroupID: groupID, Text: "oi"}},
		{name: "base64 image", request: domainSend.GroupStatusRequest{GroupID: groupID, ImageBase64: "aGk="}},
		{name: "missing group", request: domainSend.GroupStatusRequest{Text: "oi"}, wantErr: true},
		{name: "not a group", request: domainSend.GroupStatusRequest{GroupID: "5511999999999@s.whatsapp.net", Text: "oi"}, wantErr: true},
		{name: "no content", request: domainSend.GroupStatusRequest{GroupID: groupID}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGroupStatus(context.Background(), tt.request)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateGroupStatus() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
