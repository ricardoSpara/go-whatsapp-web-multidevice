package usecase

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"

	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLinkMessageTextPreservesExplicitBody(t *testing.T) {
	body := "  Oferta\nhttps://a.example/1\nhttps://b.example/2\nhttps://c.example/3  "
	assert.Equal(t, body, linkRequestText(domainSend.LinkRequest{Body: &body, Caption: "legado", Link: "https://a.example/1"}))
	empty := ""
	assert.Equal(t, "", linkRequestText(domainSend.LinkRequest{Body: &empty, Caption: "legado", Link: "https://a.example/1"}))
	assert.Equal(t, "Confira\nhttps://a.example/1", linkRequestText(domainSend.LinkRequest{Caption: " Confira ", Link: "https://a.example/1"}))
}

func TestPreviewFallbackKeepsExactTextWhenMetadataUnavailable(t *testing.T) {
	body := "  oferta\nhttps://example.com\n"
	message, err := buildLinkPreviewMessage(context.Background(), nil, types.EmptyJID, body, "http://127.0.0.1:1/", "", true)
	require.NoError(t, err)
	assert.Equal(t, body, message.GetExtendedTextMessage().GetText())
	_, err = buildLinkPreviewMessage(context.Background(), nil, types.EmptyJID, body, "http://127.0.0.1:1/", "invalid-base64", true)
	require.Error(t, err)
}

func TestCustomLinkPreviewDoesNotNeedPageMetadata(t *testing.T) {
	const link = "http://127.0.0.1:1/oferta"
	var encoded bytes.Buffer
	require.NoError(t, png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 3, 2))))
	imageBase64 := base64.StdEncoding.EncodeToString(encoded.Bytes())
	disconnected := whatsmeow.NewClient(&store.Device{}, nil)
	body := "  \n Oferta  " + link + "\t Shopee \r\nR$ 29\n" + link + "\nUse o cupom"

	message, err := buildLinkPreviewMessage(t.Context(), disconnected, types.EmptyJID, body, link, imageBase64, true)
	require.NoError(t, err)
	preview := message.GetExtendedTextMessage()
	require.NotNil(t, preview)
	assert.Equal(t, body, preview.GetText())
	assert.Equal(t, "Oferta Shopee", preview.GetTitle())
	assert.Equal(t, link, preview.GetMatchedText())
	assert.NotEmpty(t, preview.GetJPEGThumbnail())
}

func TestBuildPreviewTitle(t *testing.T) {
	const link = "https://example.com/oferta"
	tests := []struct {
		name string
		text string
		want string
	}{
		{"first nonempty line", "\n \nOferta\nSegunda linha", "Oferta"},
		{"remove URL and collapse spaces", "Oferta\t " + link + " \t Shopee", "Oferta Shopee"},
		{"Unicode length limit", strings.Repeat("á", 61), strings.Repeat("á", 60)},
		{"empty text", "\n \t", ""},
		{"URL only", link, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, buildPreviewTitle(tt.text, link))
		})
	}
}

func TestApplyCustomLinkPreviewImagePreservesPageMetadata(t *testing.T) {
	var encoded bytes.Buffer
	require.NoError(t, png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1))))
	metadata := utils.Metadata{
		Title:       "Page title",
		Description: "Page description",
		Image:       "https://example.com/og.png",
		ImageThumb:  []byte("old image thumbnail"),
		JPEGThumb:   []byte("old jpeg thumbnail"),
	}

	err := applyCustomLinkPreviewImage(&metadata, base64.StdEncoding.EncodeToString(encoded.Bytes()))
	require.NoError(t, err)
	assert.Equal(t, "Page title", metadata.Title)
	assert.Equal(t, "Page description", metadata.Description)
	assert.Equal(t, "https://example.com/og.png", metadata.Image)
	assert.NotEqual(t, []byte("old image thumbnail"), metadata.ImageThumb)
	assert.NotEqual(t, []byte("old jpeg thumbnail"), metadata.JPEGThumb)
	require.NotNil(t, metadata.Width)
	require.NotNil(t, metadata.Height)
	assert.Equal(t, uint32(1), *metadata.Width)
	assert.Equal(t, uint32(1), *metadata.Height)
}

func TestApplyCustomLinkPreviewImageRejectsMalformedSource(t *testing.T) {
	err := applyCustomLinkPreviewImage(&utils.Metadata{}, "not-base64")
	assert.Error(t, err)
}
