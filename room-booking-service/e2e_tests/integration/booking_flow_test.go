package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestBookingFlow_CreateRoomScheduleSlotBooking(t *testing.T) {
	env := setupTestEnv(t)
	client := env.server.Client()

	adminToken := mustDummyLogin(t, client, env.server.URL, "admin")
	userToken := mustDummyLogin(t, client, env.server.URL, "user")

	roomID := mustCreateRoom(t, client, env.server.URL, adminToken)
	mustCreateSchedule(t, client, env.server.URL, adminToken, roomID)

	slotID := mustGetFirstSlotID(t, client, env.server.URL, userToken, roomID, nextDayString())
	bookingID := mustCreateBooking(t, client, env.server.URL, userToken, slotID)

	if bookingID == "" {
		t.Fatal("expected booking id")
	}

	resp, body := getJSON(t, client, env.server.URL+"/bookings/my", userToken)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status %d body=%s", resp.StatusCode, string(body))
	}

	var parsed struct {
		Bookings []struct {
			ID     string `json:"id"`
			SlotID string `json:"slotId"`
			Status string `json:"status"`
		} `json:"bookings"`
	}

	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal bookings/my: %v", err)
	}

	if len(parsed.Bookings) != 1 {
		t.Fatalf("expected 1 booking, got %d body=%s", len(parsed.Bookings), string(body))
	}

	if parsed.Bookings[0].ID != bookingID {
		t.Fatalf("unexpected booking id: %s", parsed.Bookings[0].ID)
	}

	if parsed.Bookings[0].SlotID != slotID {
		t.Fatalf("unexpected slot id: %s", parsed.Bookings[0].SlotID)
	}

	if parsed.Bookings[0].Status != "active" {
		t.Fatalf("unexpected status: %s", parsed.Bookings[0].Status)
	}
}

func mustDummyLogin(t *testing.T, client *http.Client, baseURL string, role string) string {
	t.Helper()

	resp, body := postJSON(t, client, baseURL+"/dummyLogin", "", map[string]any{
		"role": role,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dummy login failed status=%d body=%s", resp.StatusCode, string(body))
	}

	var parsed struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal dummy login: %v", err)
	}

	if parsed.Token == "" {
		t.Fatalf("empty token body=%s", string(body))
	}

	return parsed.Token
}

func mustCreateRoom(t *testing.T, client *http.Client, baseURL string, token string) string {
	t.Helper()

	resp, body := postJSON(t, client, baseURL+"/rooms/create", token, map[string]any{
		"name":     "Room A",
		"capacity": 6,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create room failed status=%d body=%s", resp.StatusCode, string(body))
	}

	var parsed struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal create room: %v", err)
	}

	if parsed.Room.ID == "" {
		t.Fatalf("empty room id body=%s", string(body))
	}

	return parsed.Room.ID
}

func mustCreateSchedule(t *testing.T, client *http.Client, baseURL string, token string, roomID string) {
	t.Helper()

	resp, body := postJSON(t, client, baseURL+"/rooms/"+roomID+"/schedule/create", token, map[string]any{
		"roomId":     roomID,
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  "09:00",
		"endTime":    "18:00",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create schedule failed status=%d body=%s", resp.StatusCode, string(body))
	}
}

func mustGetFirstSlotID(t *testing.T, client *http.Client, baseURL string, token string, roomID string, date string) string {
	t.Helper()

	resp, body := getJSON(t, client, baseURL+"/rooms/"+roomID+"/slots/list?date="+date, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list slots failed status=%d body=%s", resp.StatusCode, string(body))
	}

	var parsed struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal list slots: %v", err)
	}

	if len(parsed.Slots) == 0 {
		t.Fatalf("expected slots, got none body=%s", string(body))
	}

	return parsed.Slots[0].ID
}

func mustCreateBooking(t *testing.T, client *http.Client, baseURL string, token string, slotID string) string {
	t.Helper()

	resp, body := postJSON(t, client, baseURL+"/bookings/create", token, map[string]any{
		"slotId": slotID,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking failed status=%d body=%s", resp.StatusCode, string(body))
	}

	var parsed struct {
		Booking struct {
			ID string `json:"id"`
		} `json:"booking"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal create booking: %v", err)
	}

	if parsed.Booking.ID == "" {
		t.Fatalf("empty booking id body=%s", string(body))
	}

	return parsed.Booking.ID
}
