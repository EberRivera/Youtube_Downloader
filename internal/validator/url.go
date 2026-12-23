
package validator

import (
	"fmt"
	"net/url"
	"strings"
)

// ValidateURL normaliza y verifica que la URL sea una dirección HTTPS válida sin credenciales.
func ValidateURL(rawURL string) (string, error) {
	cleaned := strings.TrimSpace(rawURL)

	if cleaned == "" {
		return "", fmt.Errorf("la URL no puede estar vacía")
	}

	parsed, err := url.Parse(cleaned)
	if err != nil {
		return "", fmt.Errorf("URL inválida: %w", err)
	}

	if parsed.Scheme != "https" {
		return "", fmt.Errorf("solamente se permiten URLs HTTPS")
	}

	if parsed.Host == "" || parsed.User != nil {
		return "", fmt.Errorf("URL no válida")
	}

	return cleaned, nil
}
