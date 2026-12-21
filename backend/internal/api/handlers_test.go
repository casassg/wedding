package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPostRSVP_Closed(t *testing.T) {
	router := NewRouter(nil, nil, nil)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/invite/TEST123/rsvp",
		strings.NewReader(`{"adult_count":2,"kid_count":0}`),
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusGone, rec.Code)

	var resp ErrorResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.Equal(t, "RSVP is closed", resp.Error)
}

func TestPostTravel_Closed(t *testing.T) {
	router := NewRouter(nil, nil, nil)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/invite/TEST123/travel",
		strings.NewReader(`{"bus_to":"thursday","pickup":"sap"}`),
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusGone, rec.Code)

	var resp ErrorResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.Equal(t, "Travel updates are closed", resp.Error)
}
