package controllers

import "os"

var keycloakUrl = os.Getenv("KEYCLOAK_URL")
var realm = os.Getenv("KEYCLOAK_REALM")
var clientId = os.Getenv("KEYCLOAK_CLIENT_ID")
var clientSecret = os.Getenv("KEYCLOAK_CLIENT_SECRET")
