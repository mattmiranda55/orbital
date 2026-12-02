package thumbs

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"go.laravel.com/config"
)

const route = "/api/thumb"

var ErrInvalidSignature = errors.New("thumbs: invalid signature")

// URL signs the relative path, since the framework's signed routes bind a host and scheme that differ between jobs and proxied requests.
func URL(ctx context.Context, source *string, width int) *string {
	if source == nil {
		return nil
	}

	query := canonical(*source, strconv.Itoa(width))
	link := route + "?" + query + "&signature=" + sign(ctx, query)

	return &link
}

// Verify checks a request for a URL built by URL and returns its source and width.
func Verify(ctx context.Context, link *url.URL) (string, int, error) {
	values := link.Query()
	source, width := values.Get("u"), values.Get("w")

	given, err := hex.DecodeString(values.Get("signature"))
	if err != nil || link.Path != route || !hmac.Equal(given, mac(ctx, canonical(source, width))) {
		return "", 0, ErrInvalidSignature
	}

	pixels, err := strconv.Atoi(width)
	if err != nil {
		return "", 0, ErrInvalidSignature
	}

	return source, pixels, nil
}

// Resign re-signs a thumbnail URL signed by another key or scheme, such as the PHP app's.
func Resign(ctx context.Context, link *string) (*string, error) {
	if link == nil {
		return nil, nil
	}
	parsed, err := url.Parse(*link)
	if err != nil {
		return nil, err
	}
	source := parsed.Query().Get("u")
	width, err := strconv.Atoi(parsed.Query().Get("w"))
	if err != nil || source == "" {
		return nil, fmt.Errorf("thumbs: %q is not a thumbnail URL", *link)
	}

	return URL(ctx, &source, width), nil
}

// Path keeps the PHP app's naming, so thumbnails it already cached are served without a re-fetch.
func Path(source string, width int) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("%d|%s", width, source)))

	return "thumbs/" + hex.EncodeToString(sum[:]) + ".webp"
}

func canonical(source, width string) string {
	return url.Values{"u": {source}, "w": {width}}.Encode()
}

func sign(ctx context.Context, query string) string {
	return hex.EncodeToString(mac(ctx, query))
}

func mac(ctx context.Context, query string) []byte {
	hash := hmac.New(sha256.New, []byte(config.From(ctx).App.Key))
	hash.Write([]byte(route + "?" + query))

	return hash.Sum(nil)
}
