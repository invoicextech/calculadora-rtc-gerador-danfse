package utils_strings

import (
	"math"
	"strings"
)

func SanitizarAmpersand(xmlBytes []byte) []byte {

	s := string(xmlBytes)
	if !strings.Contains(s, "&") {
		return xmlBytes
	}

	var b strings.Builder
	b.Grow(len(s) + 16)

	for i := 0; i < len(s); {
		// Literal XML regions are copied byte-for-byte; if unterminated, leave
		// the remainder untouched so encoding/xml still reports malformed input.
		open, close := "", ""
		switch {
		case strings.HasPrefix(s[i:], "<![CDATA["):
			open, close = "<![CDATA[", "]]>"
		case strings.HasPrefix(s[i:], "<!--"):
			open, close = "<!--", "-->"
		case strings.HasPrefix(s[i:], "<?"):
			open, close = "<?", "?>"
		}
		if open != "" {
			start := i
			if end := strings.Index(s[i+len(open):], close); end >= 0 {
				i += len(open) + end + len(close)
			} else {
				i = len(s)
			}
			b.WriteString(s[start:i])
			continue
		}
		if s[i] != '&' {
			b.WriteByte(s[i])
			i++
			continue
		}

		entityEnd := -1
		for _, entity := range []string{"&amp;", "&lt;", "&gt;", "&quot;", "&apos;"} {
			if strings.HasPrefix(s[i:], entity) {
				entityEnd = i + len(entity)
				break
			}
		}
		if entityEnd < 0 && i+2 < len(s) && s[i+1] == '#' {
			j := i + 2
			hexadecimal := j < len(s) && s[j] == 'x'
			if hexadecimal {
				j++
			}
			digits := 0
			for j < len(s) && ((s[j] >= '0' && s[j] <= '9') || (hexadecimal && ((s[j] >= 'a' && s[j] <= 'f') || (s[j] >= 'A' && s[j] <= 'F')))) {
				digits++
				j++
			}
			if digits > 0 && j < len(s) && s[j] == ';' {
				entityEnd = j + 1
			}
		}
		if entityEnd >= 0 {
			b.WriteString(s[i:entityEnd])
			i = entityEnd
		} else {
			b.WriteString("&amp;")
			i++
		}
	}

	return []byte(b.String())
}
func TruncarTexto(texto string, maxLinhas, maxCars int) string {

	if texto == "" || maxLinhas <= 0 || maxCars <= 0 {
		return ""
	}

	segmentos := strings.Split(texto, "\n")
	var out []string
	usadas := 0
	truncou := false

	for _, seg := range segmentos {

		if usadas >= maxLinhas {
			truncou = true
			break
		}

		runes := []rune(seg)
		necess := 1
		if len(runes) > 0 {
			necess = int(math.Ceil(float64(len(runes)) / float64(maxCars)))
		}

		if usadas+necess <= maxLinhas {
			out = append(out, seg)
			usadas += necess
			continue
		}

		limite := (maxLinhas - usadas) * maxCars
		if len(runes) > limite {
			out = append(out, string(runes[:limite]))
		} else {
			out = append(out, seg)
		}

		usadas = maxLinhas
		truncou = true
		break
	}

	res := strings.Join(out, "\n")
	if truncou {
		res = strings.TrimRight(res, " \n") + "..."
	}

	return res
}

// TruncarPorTamanho corta o texto para no máximo maxCars caracteres (preservando quebras de linha
// internas) e adiciona reticências quando precisar cortar, reservando 3 caracteres para elas.
func TruncarPorTamanho(texto string, maxCars int) string {

	runes := []rune(texto)
	if len(runes) <= maxCars {
		return texto
	}

	limite := maxCars - 3
	if limite < 0 {
		limite = 0
	}

	return strings.TrimRight(string(runes[:limite]), " \n") + "..."
}

// TruncarComReticencias corta o conteúdo em maxConteudo caracteres e reserva
// três caracteres adicionais para as reticências quando houver corte.
func TruncarComReticencias(texto string, maxConteudo int) string {
	runes := []rune(texto)
	if len(runes) <= maxConteudo {
		return texto
	}
	if maxConteudo < 0 {
		maxConteudo = 0
	}
	return strings.TrimRight(string(runes[:maxConteudo]), " \n") + "..."
}
