package thumbnails

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"time"

	"github.com/gen2brain/webp"
	"go.laravel.com/httpclient"
	"go.laravel.com/storage"
	"go.laravel.com/web"
	"golang.org/x/image/draw"

	"app/thumbs"
)

// Show fetches a remote image once, shrinks it to the requested width and keeps it as WebP in storage.
func Show(r *web.Request) *web.Response {
	source, width, err := thumbs.Verify(r, r.URL)
	if err != nil {
		return web.Abort(http.StatusForbidden)
	}
	path := thumbs.Path(source, width)

	missing, err := storage.Missing(r, path)
	if err != nil {
		return web.Fail(err)
	}
	if missing {
		res, err := httpclient.Timeout(20*time.Second).EnsureSuccessful().Get(r, source)
		if err != nil {
			return web.Fail(err)
		}
		resized, err := resize(res.Body, width, source)
		if err != nil {
			return web.Fail(err)
		}
		if err := storage.Put(r, path, resized); err != nil {
			return web.Fail(err)
		}
	}

	contents, err := storage.Get(r, path)
	if err != nil {
		return web.Fail(err)
	}

	// the signed URL pins source and width, so the bytes never change...
	return web.Text(string(contents)).
		WithHeader("Content-Type", "image/webp").
		WithHeader("Cache-Control", "public, max-age=31536000, immutable")
}

func resize(contents []byte, width int, source string) ([]byte, error) {
	original, _, err := image.Decode(bytes.NewReader(contents))
	if err != nil {
		return nil, fmt.Errorf("not a readable image: %s: %w", source, err)
	}

	bounds := original.Bounds()
	width = min(width, bounds.Dx())
	height := max(1, bounds.Dy()*width/bounds.Dx())

	scaled := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), original, bounds, draw.Over, nil)

	var encoded bytes.Buffer
	if err := webp.Encode(&encoded, scaled, webp.Options{Quality: 80}); err != nil {
		return nil, err
	}

	return encoded.Bytes(), nil
}
