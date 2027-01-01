package http

func validPermissionResponse(path string, data map[string]interface{}) bool {
	switch path {
	case "/openApi/v1/account/apiPermissions":
		key, keyOK := data["apiKey"].(string)
		_, permissionsOK := data["permissions"].([]interface{})
		return keyOK && key != "" && permissionsOK
	case "/openApi/v1/account/apiRestrictions":
		_, readingOK := data["enableReading"].(bool)
		_, restrictOK := data["ipRestrict"].(bool)
		return readingOK && restrictOK
	default:
		return true
	}
}
