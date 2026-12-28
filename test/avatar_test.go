package test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
)

// picture vẽ ảnh một màu.
func picture(width, height int, c color.Color) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, c)
		}
	}
	return img
}

func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAvatar(t *testing.T) {
	e := setup(t)
	c, ctx := http.DefaultClient, context.Background()
	api, adm := e.public.URL+"/api/v1", e.admin.URL+"/api/admin"
	register := func(name string) (tokens, response) {
		r := expect(t, call(t, c, "POST", api+"/auth/register", "", m{"username": name, "password": "password-1"}), 201, "OK")
		return decode[tokens](t, r), r
	}
	upload := func(token string, data []byte) response {
		t.Helper()
		req, err := http.NewRequest("PUT", api+"/me/avatar", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := response{Status: res.StatusCode}
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	avatar := func(token string) []byte {
		t.Helper()
		req, err := http.NewRequest("GET", api+"/me/avatar", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/jpeg" {
			t.Fatalf("avatar: %d %v %s, %v", res.StatusCode, res.Header, body, err)
		}
		return body
	}
	none := func(token string) {
		t.Helper()
		expect(t, call(t, c, "GET", api+"/me/avatar", token, nil), 404, "NOT_FOUND")
	}
	near := func(got color.Color, r, g, b uint32) bool {
		gr, gg, gb, _ := got.RGBA()
		diff := func(a, b uint32) bool { return max(a>>8, b)-min(a>>8, b) <= 6 }
		return diff(gr, r) && diff(gg, g) && diff(gb, b)
	}

	me, registered := register("player.one")
	other, _ := register("player.two")
	token := me.AccessToken
	none(token)
	expect(t, call(t, c, "DELETE", api+"/me/avatar", token, nil), 200, "OK")

	red := color.NRGBA{200, 30, 30, 255}
	for _, tc := range []struct{ w, h, wantW, wantH int }{
		{1000, 500, 256, 128}, {500, 1000, 128, 256}, {600, 600, 256, 256}, {100, 50, 100, 50}, {2048, 1, 256, 1},
	} {
		for name, data := range map[string][]byte{"png": pngOf(t, picture(tc.w, tc.h, red)), "jpeg": jpegOf(t, picture(tc.w, tc.h, red))} {
			expect(t, upload(token, data), 200, "OK")
			img, err := jpeg.Decode(bytes.NewReader(avatar(token)))
			if err != nil {
				t.Fatal(err)
			}
			if b := img.Bounds(); b.Dx() != tc.wantW || b.Dy() != tc.wantH {
				t.Fatalf("%s %dx%d became %v", name, tc.w, tc.h, b)
			}
			if !near(img.At(0, 0), 200, 30, 30) {
				t.Fatalf("%s color = %v", name, img.At(0, 0))
			}
		}
	}
	// Vùng trong suốt thành nền trắng.
	expect(t, upload(token, pngOf(t, picture(300, 300, color.NRGBA{}))), 200, "OK")
	current := avatar(token)
	img, err := jpeg.Decode(bytes.NewReader(current))
	if err != nil || !near(img.At(100, 100), 255, 255, 255) {
		t.Fatalf("transparent became %v, %v", img, err)
	}
	none(other.AccessToken) // không thấy ảnh của người khác

	// Hồ sơ không kèm avatar.
	profile := expect(t, call(t, c, "GET", api+"/me", token, nil), 200, "OK")
	login := expect(t, call(t, c, "POST", api+"/auth/login", "", m{"username": "player.one", "password": "password-1"}), 200, "OK")
	patched := expect(t, call(t, c, "PATCH", api+"/me", token, m{"display_name": "One"}), 200, "OK")
	for _, r := range []response{registered, login, profile, patched} {
		if strings.Contains(string(r.Data), "avatar") {
			t.Fatalf("unexpected avatar: %s", r.Data)
		}
	}

	// Ảnh sai không thay ảnh đang có.
	expect(t, upload("", jpegOf(t, picture(10, 10, red))), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "GET", api+"/me/avatar", "", nil), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "DELETE", api+"/me/avatar", "", nil), 401, "INVALID_TOKEN")
	valid := pngOf(t, picture(64, 64, red))
	for name, data := range map[string][]byte{
		"empty": nil, "text": []byte("not an image"), "gif": []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
		"truncated": valid[:len(valid)/2], "too wide": pngOf(t, picture(2049, 1, red)),
		"too large": append(bytes.Clone(valid), make([]byte, 2<<20)...),
	} {
		r := expect(t, upload(token, data), 400, "VALIDATION_ERROR")
		if string(r.Data) != `{"field":"avatar"}` {
			t.Fatalf("%s: data = %s", name, r.Data)
		}
	}
	if !bytes.Equal(avatar(token), current) {
		t.Fatal("a rejected upload changed the avatar")
	}

	// Giới hạn theo từng người chơi.
	for range 20 {
		expect(t, upload(other.AccessToken, valid), 200, "OK")
	}
	expect(t, upload(other.AccessToken, valid), 429, "RATE_LIMITED")

	// Trang Admin.
	root := browser(t)
	path := adm + "/players/" + me.Player.ID + "/avatar"
	expect(t, call(t, c, "GET", path, "", nil), 401, "UNAUTHENTICATED")
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	res, err := root.Get(path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/jpeg" || !bytes.Equal(body, current) {
		t.Fatalf("admin avatar: %d %v, %d bytes, %v", res.StatusCode, res.Header, len(body), err)
	}

	expect(t, call(t, c, "DELETE", api+"/me/avatar", token, nil), 200, "OK")
	none(token)
	expect(t, call(t, root, "GET", path, "", nil), 404, "NOT_FOUND")

	// Xóa hẳn tài khoản thì ảnh mất theo.
	if _, err := e.db.Pool.Exec(ctx, `UPDATE players SET archived_at=now()-interval '1 year' WHERE id=$1`, other.Player.ID); err != nil {
		t.Fatal(err)
	}
	expect(t, call(t, root, "DELETE", adm+"/players/"+other.Player.ID, "", nil), 200, "OK")
	var left int
	if err := e.db.Pool.QueryRow(ctx, `SELECT count(*) FROM player_avatars`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("avatars left = %d, %v", left, err)
	}
}
