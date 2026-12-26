//go:generate go tool oapi-codegen -config config.yaml https://fra1.mirror.jellyfin.org/releases/openapi/stable/jellyfin-openapi-12.4.json
package jellyfin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/spf13/viper"

	"github.com/donkahlero/jellypod/config"
	"github.com/donkahlero/jellypod/model"
)

var _ Jellyfin = (*jellyfin)(nil)

type Jellyfin interface {
	Login() error
	AlbumArtists() ([]*model.Artist, error)
	Albums(artist *model.Artist) ([]*model.Album, error)
	Tracks(album *model.Album) ([]*model.Track, error)
	Download(track *model.Track) error
}

type jellyfin struct {
	client *ClientWithResponses
}

func New() (Jellyfin, error) {
	c, err := NewClientWithResponses(viper.GetString(config.KeyJellyfinURL), WithHTTPClient(&http.Client{}))
	if err != nil {
		return nil, err
	}

	return &jellyfin{
		client: c,
	}, nil
}

func (j *jellyfin) Login() error {
	resp, err := j.client.AuthenticateUserByNameWithResponse(context.Background(), AuthenticateUserByNameJSONRequestBody{
		Username: new(viper.GetString(config.KeyJellyfinUser)),
		Pw:       new(viper.GetString(config.KeyJellyfinPass)),
	}, authHeader(""))
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("login failed: status %d", resp.StatusCode())
	}

	var result AuthenticationResult
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return fmt.Errorf("decode login response: %w", err)
	}

	if result.AccessToken == nil {
		return errors.New("login response contains no access token")
	}

	if baseClient, ok := j.client.ClientInterface.(*Client); ok {
		baseClient.RequestEditors = append(baseClient.RequestEditors, authHeader(*result.AccessToken))
	}

	return nil
}

// AlbumArtists returns all album artists. Their Albums are not loaded.
func (j *jellyfin) AlbumArtists() ([]*model.Artist, error) {
	resp, err := j.client.GetAlbumArtistsWithResponse(context.Background(), &GetAlbumArtistsParams{})
	if err != nil {
		return nil, err
	}

	items, err := decodeItems(resp.StatusCode(), resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch album artists: %w", err)
	}

	ret := make([]*model.Artist, 0, len(items))

	for _, item := range items {
		if item.Name == nil || item.Id == nil {
			continue
		}

		ret = append(ret, &model.Artist{
			ID:   *item.Id,
			Name: *item.Name,
		})
	}

	return ret, nil
}

// Albums returns all albums of the artist and sets them as artist.Albums.
func (j *jellyfin) Albums(artist *model.Artist) ([]*model.Album, error) {
	resp, err := j.client.GetItemsWithResponse(context.Background(), &GetItemsParams{
		AlbumArtistIds:   new([]uuid.UUID{artist.ID}),
		IncludeItemTypes: new([]BaseItemKind{BaseItemKindMusicAlbum}),
		Recursive:        new(true),
		SortBy:           new([]ItemSortBy{ItemSortByProductionYear, ItemSortBySortName}),
	})
	if err != nil {
		return nil, err
	}

	items, err := decodeItems(resp.StatusCode(), resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch albums of %s: %w", artist, err)
	}

	ret := make([]*model.Album, 0, len(items))

	for _, item := range items {
		if item.Name == nil || item.Id == nil {
			continue
		}

		ret = append(ret, &model.Album{
			ID:   *item.Id,
			Name: *item.Name,
		})
	}

	artist.Albums = ret

	return ret, nil
}

// Tracks returns all tracks of the album and sets them as album.Tracks.
func (j *jellyfin) Tracks(album *model.Album) ([]*model.Track, error) {
	resp, err := j.client.GetItemsWithResponse(context.Background(), &GetItemsParams{
		ParentId:         &album.ID,
		IncludeItemTypes: new([]BaseItemKind{BaseItemKindAudio}),
		Recursive:        new(true),
		SortBy:           new([]ItemSortBy{ItemSortByParentIndexNumber, ItemSortByIndexNumber, ItemSortBySortName}),
	})
	if err != nil {
		return nil, err
	}

	items, err := decodeItems(resp.StatusCode(), resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch tracks of %s: %w", album, err)
	}

	ret := make([]*model.Track, 0, len(items))

	for _, item := range items {
		if item.Name == nil || item.Id == nil {
			continue
		}

		track := &model.Track{
			ID:   *item.Id,
			Name: *item.Name,
		}

		if item.IndexNumber != nil {
			track.Number = int(*item.IndexNumber)
		}

		if item.ParentIndexNumber != nil {
			track.Disc = int(*item.ParentIndexNumber)
		}

		ret = append(ret, track)
	}

	album.Tracks = ret

	return ret, nil
}

// Download fetches the original file of the track and sets track.Data and track.FileName.
func (j *jellyfin) Download(track *model.Track) error {
	resp, err := j.client.GetDownloadWithResponse(context.Background(), track.ID)
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("download %s: unexpected status %d", track, resp.StatusCode())
	}

	track.Data = resp.Body
	track.FileName = fileName(resp.HTTPResponse.Header, track.Name)

	return nil
}

// fileName takes the file name from the Content-Disposition header and falls back
// to the given name plus an extension derived from the Content-Type.
func fileName(header http.Header, fallback string) string {
	if _, params, err := mime.ParseMediaType(header.Get("Content-Disposition")); err == nil {
		if name := filepath.Base(params["filename"]); name != "." && name != "/" {
			return name
		}
	}

	if mediaType, _, err := mime.ParseMediaType(header.Get("Content-Type")); err == nil {
		if exts, err := mime.ExtensionsByType(mediaType); err == nil && len(exts) > 0 {
			return fallback + exts[0]
		}
	}

	return fallback
}

// decodeItems decodes the body manually, because the generated client only fills
// JSON200 for an exact "application/json" Content-Type.
func decodeItems(statusCode int, body []byte) ([]BaseItemDto, error) {
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", statusCode)
	}

	var result BaseItemDtoQueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if result.Items == nil {
		return nil, nil
	}

	return *result.Items, nil
}

func authHeader(accessToken string) func(context.Context, *http.Request) error {
	authorization := "MediaBrowser Client=\"jellypod\""
	authorization += ", Device=\"PC\""
	authorization += ", DeviceId=\"jellypod-alpha-01\""
	authorization += ", Version=\"1.0.0\""

	if accessToken != "" {
		authorization += ", Token=\"" + accessToken + "\""
	}

	return func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", authorization)
		req.Header.Set("Content-Type", "application/json")

		return nil
	}
}
