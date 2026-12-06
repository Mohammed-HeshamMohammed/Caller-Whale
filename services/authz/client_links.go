package main

// A client's people (D127, D134). crm-core keeps the agency's clients and links each client-role member to one of them, naming one
// main contact; it tells authz here, so the rules know who may invite and remove that client's colleagues, and the member list
// (read by messaging and auth) says which client each of them belongs to.

import (
	"net/http"
	"slices"
)

// putClient answers PUT /v1/orgs/{org}/members/{user}/client {client_id, main}: links a client-role member to a client, or unlinks
// them with an empty client_id.
func (s *server) putClient(w http.ResponseWriter, r *http.Request) error {
	org, err := s.workspace(r)
	if err != nil {
		return err
	}
	user := r.PathValue("user")
	if !validID(user) {
		return bad("That is not a person's id.")
	}
	var body struct {
		ClientID string `json:"client_id"`
		Main     bool   `json:"main"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	if body.ClientID != "" && !validID(body.ClientID) {
		return bad("That is not a client's id.")
	}
	m, found, err := s.rules.membership(r.Context(), org, user)
	if err != nil {
		return store(err)
	}
	if !found {
		return newError(http.StatusNotFound, "not_found", "That person is not in this workspace.")
	}
	if body.ClientID != "" && !slices.Contains(m.Roles, "client") {
		return bad("Only a person with the client role belongs to a client.")
	}
	if _, err := s.rules.setClient(r.Context(), org, user, body.ClientID, body.Main); err != nil {
		return store(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"user_id": user, "client_id": body.ClientID, "client_main": body.Main && body.ClientID != ""})
	return nil
}
