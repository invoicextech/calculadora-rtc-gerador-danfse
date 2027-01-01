package renderer

import (
	"bytes"
	"compress/zlib"
	"context"
	"io"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"danfse-service/internal/domain/models"
	"danfse-service/internal/domain/presentation"
	"danfse-service/internal/service"
)

func TestRenderer_ProducesA4PDF(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}

	presenter := service.NovoServicoApresentacaoDanfse()
	tests := []struct {
		ambGer        string
		tpAmb         int
		gerador, tipo string
		aviso         bool
	}{
		{"1", 1, "Prefeitura", "Produção", false},
		{"1", 2, "Prefeitura", "Homologação", true},
		{"2", 1, "Sistema Nacional da NFS-e", "Produção", false},
		{"2", 2, "Sistema Nacional da NFS-e", "Homologação", true},
	}
	for _, tc := range tests {
		nota := models.NFSe{}
		nota.MarcaDagua = "CANCELADA"
		nota.InfNFSe.Id = "NFS123456"
		nota.InfNFSe.NNFSe = "1"
		nota.InfNFSe.AmbGer = tc.ambGer
		nota.InfNFSe.Emit.EnderNac.XMun = "São Paulo"
		nota.InfNFSe.Emit.EnderNac.UF = "SP"
		nota.InfNFSe.DPS.InfDPS.TpAmb = tc.tpAmb
		nota.InfNFSe.DPS.InfDPS.TpEmit = 1
		nota.InfNFSe.DPS.InfDPS.Serv.CServ.XDescServ = "Serviço de teste"
		nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.UF = "SP"
		nota.InfNFSe.DPS.InfDPS.Serv.LocPrest.Pais = "Brasil"
		nota.InfNFSe.DPS.InfDPS.Valores.VServPrest.VServ = 100
		nota.InfNFSe.Valores.VLiq = 100
		nota.ExibicaoDescServ = "Serviço de teste"
		nota.ExibicaoCompl = "Informações complementares"
		nota.ExibicaoLinhaTributos = "Totais aproximados dos Tributos: -"

		doc := presenter.Apresentar(nota)
		pdf, err := renderer.Renderizar(context.Background(), doc)
		if err != nil {
			t.Fatal(err)
		}
		assertPDFBasic(t, pdf)
		pdfPath := writePDFToTempDir(t, "direct.pdf", pdf)
		assertPDFPageCount(t, pdfPath)
		assertPDFPageSizeA4(t, pdfPath)
		text := pdfText(t, pdfPath)
		if !strings.Contains(text, "São Paulo / SP") {
			t.Errorf("ambGer=%s tpAmb=%d: cabeçalho não contém Município: São Paulo / SP", tc.ambGer, tc.tpAmb)
		}
		if !strings.Contains(text, tc.gerador) || !strings.Contains(text, "Tipo de Ambiente: "+tc.tipo) {
			t.Errorf("ambGer=%s tpAmb=%d: textos de cabeçalho não correspondem: %q", tc.ambGer, tc.tpAmb, text)
		}
		hasWarning := strings.Contains(text, "SEM VALIDADE JURÍDICA")
		if hasWarning != tc.aviso {
			t.Errorf("tpAmb=%d ambGer=%s: aviso jurídico=%t, want %t", tc.tpAmb, tc.ambGer, hasWarning, tc.aviso)
		}

		words := pdfWords(t, pdfPath)
		var municipioLabel, municipioSao, municipioPaulo, municipioUF, municipioSeparador bool
		var geradorAmbiente, geradorLabel, geradorFinal bool
		for _, word := range words {
			if word.yMin >= 0.30 && word.yMax <= 0.85 && word.xMin >= 15.50 {
				municipioLabel = municipioLabel || word.texto == "Município:"
				municipioSao = municipioSao || word.texto == "São"
				municipioPaulo = municipioPaulo || word.texto == "Paulo"
				municipioUF = municipioUF || word.texto == "SP"
				municipioSeparador = municipioSeparador || word.texto == "/"
				if word.xMax > colXEndCM+0.05 {
					t.Errorf("município/UF excede quadro: %q xMax=%.2f cm", word.texto, word.xMax)
				}
			}
			if word.yMin >= 0.85 && word.yMax <= 1.25 && word.xMin >= 15.50 {
				geradorAmbiente = geradorAmbiente || word.texto == "Ambiente"
				geradorLabel = geradorLabel || word.texto == "Gerador:"
				geradorFinal = geradorFinal || word.texto == "Prefeitura" || word.texto == "NFS-e"
				if word.xMax > colXEndCM+0.05 {
					t.Errorf("ambiente gerador excede quadro: %q xMax=%.2f cm", word.texto, word.xMax)
				}
			}
		}
		if !municipioLabel || !municipioSao || !municipioPaulo || !municipioUF || !municipioSeparador || !geradorAmbiente || !geradorLabel || !geradorFinal {
			t.Errorf("ambGer=%s: texto de município/gerador não foi encontrado na faixa geométrica do cabeçalho", tc.ambGer)
		}
	}
}

func TestRenderer_PageLayoutSuppressesOptionalBlocks(t *testing.T) {
	doc := presentation.DocumentoDanfse{
		Tributacoes: struct {
			Municipal presentation.DadosTributacaoMunicipal
			Federal   presentation.DadosTributacaoFederal
			IBSCBS    presentation.DadosTributacaoIBSCBS
		}{Municipal: presentation.DadosTributacaoMunicipal{Visivel: true}},
	}
	layout := montarLayoutPagina(doc)
	tomDiff := layout.alturaDestinatario - layout.alturaTomador
	if math.Abs(tomDiff-suppressedPartyBlockHeightCM) > 1e-9 {
		t.Fatalf("tomador suprimido: altura %.2f, want %.2f", tomDiff, suppressedPartyBlockHeightCM)
	}
	destDiff := layout.alturaIntermediario - layout.alturaDestinatario
	if math.Abs(destDiff-suppressedPartyBlockHeightCM) > 1e-9 {
		t.Fatalf("destinatário suprimido: altura %.2f, want %.2f", destDiff, suppressedPartyBlockHeightCM)
	}
	intDiff := layout.serviceTop - layout.alturaIntermediario
	if math.Abs(intDiff-suppressedPartyBlockHeightCM) > 1e-9 {
		t.Fatalf("intermediário suprimido: altura %.2f, want %.2f", intDiff, suppressedPartyBlockHeightCM)
	}
	// Com ISSQN visível, federalTop usa a altura completa do bloco municipal.
	munDiff := layout.federalTop - layout.municipalTop
	if math.Abs(munDiff-municipalBlockHeightCM) > 1e-9 {
		t.Fatalf("municipal sempre visível: altura %.2f, want %.2f", munDiff, municipalBlockHeightCM)
	}
}

// nil resolver = no municipality enrichment (non-fatal)

func minPDF(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestRenderer_ComplementaryTaxLineTop(t *testing.T) {
	// Canhoto visível → linha de tributos em yComplTributosCM
	docVisible := presentation.DocumentoDanfse{Canhoto: presentation.DadosCanhoto{Visivel: true}}
	topVisible := topoLinhaTotaisTributos(docVisible)
	if math.Abs(topVisible-yComplTributosCM) > 1e-9 {
		t.Errorf("visible receipt: tax line top = %.4f, want %.4f", topVisible, yComplTributosCM)
	}

	// Canhoto oculto → linha de tributos deslocada para baixo em canhotoHeightCM
	docHidden := presentation.DocumentoDanfse{Canhoto: presentation.DadosCanhoto{Visivel: false}}
	topHidden := topoLinhaTotaisTributos(docHidden)
	expectedHidden := yComplTributosCM + canhotoHeightCM
	if math.Abs(topHidden-expectedHidden) > 1e-9 {
		t.Errorf("hidden receipt: tax line top = %.4f, want %.4f", topHidden, expectedHidden)
	}

	tests := []struct {
		name                 string
		canhoto              bool
		variavel             string
		tributos             string
		truncado             bool
		descricao            string
		linhasComplementares int
	}{
		{"curto-com-moeda", true, "Inf. A. T. Mun.: ComplementoATMSintetico", "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 1,00; Estaduais: R$ 2,00; Municipais: R$ 3,00;", false, "", 0},
		{"longo-com-moeda-e-descricao", true, "Inf. A. T. Mun.: ComplementoATMSintetico " + strings.Repeat("conteudo variavel ", 500), "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 123.456.789.012,34; Estaduais: R$ 98.765.432.109,87; Municipais: R$ 11.222.333.444,55;", true, strings.Repeat("Descricao longa sintetica ", 40), 0},
		{"longo-percentuais-zero-sem-canhoto", false, "Inf. A. T. Mun.: ComplementoATMSintetico " + strings.Repeat("conteudo variavel ", 500), "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: 0,00%; Estaduais: 0,00%; Municipais: 0,00%;", true, "", 0},
		{"longo-simples-seis", true, "Inf. A. T. Mun.: ComplementoATMSintetico " + strings.Repeat("conteudo variavel ", 500), "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Simples Nacional: 6,00%;", true, "", 0},
		{"curto-simples-zero-sem-canhoto", false, "Inf. A. T. Mun.: ComplementoATMSintetico", "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Simples Nacional: 0,00%;", false, "", 0},
		{"curto-tracos", true, "Inf. A. T. Mun.: ComplementoATMSintetico", "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: -; Estaduais: -; Municipais: -;", false, "", 0},
		// A palavra de 574,98 pt cabe na medição antiga (largura - 3 pt),
		// mas não na largura efetiva do desenho, com os dois recuos de campo.
		{"limite-largura-sem-canhoto", false, "Inf. A. T. Mun.: ComplementoATMSintetico " + strings.Repeat(strings.Repeat("i", 370)+" ", 30), "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 123.456.789.012,34; Estaduais: R$ 98.765.432.109,87; Municipais: R$ 11.222.333.444,55;", true, strings.Repeat("Descricao limite sintetica ", 20), 17},
		{"longo-sem-tributos", false, "Inf. A. T. Mun.: ComplementoATMSintetico " + strings.Repeat("conteudo variavel ", 500), "", true, "", 0},
	}
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range tests {
		descricao := "Servico sintetico"
		if tc.descricao != "" {
			descricao = tc.descricao
			if len([]rune(descricao)) > 1297 {
				t.Fatalf("%s: descrição de teste excede o limite de 1297 runas", tc.name)
			}
		}
		doc := presentation.DocumentoDanfse{
			Partes: presentation.DadosPartes{
				Tomador:       presentation.SecaoParte{Visivel: true},
				Destinatario:  presentation.SecaoParte{Visivel: true},
				Intermediario: presentation.SecaoParte{Visivel: true},
			},
			Servico: presentation.DadosServico{DescServ: descricao},
			Tributacoes: struct {
				Municipal presentation.DadosTributacaoMunicipal
				Federal   presentation.DadosTributacaoFederal
				IBSCBS    presentation.DadosTributacaoIBSCBS
			}{Municipal: presentation.DadosTributacaoMunicipal{Visivel: true}},
			InformacoesComplementares: presentation.DadosInformacoesComplementares{
				Conteudo:      tc.variavel,
				LinhaTributos: tc.tributos,
			},
			Canhoto: presentation.DadosCanhoto{Visivel: tc.canhoto},
		}
		pdf, err := renderer.Renderizar(context.Background(), doc)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		pdfPath := writePDFToTempDir(t, tc.name+".pdf", pdf)
		assertPDFPageCount(t, pdfPath)
		assertPDFPageSizeA4(t, pdfPath)
		text := pdfText(t, pdfPath)
		normalized := strings.Join(strings.Fields(text), " ")
		fixed := strings.Join(strings.Fields(tc.tributos), " ")
		if count := strings.Count(normalized, fixed); fixed != "" && count != 1 {
			t.Errorf("%s: totais fixos incompletos/duplicados (%d ocorrências): %q", tc.name, count, text)
		}
		atmSegment := "Inf. A. T. Mun.: ComplementoATMSintetico"
		if count := strings.Count(normalized, atmSegment); count != 1 {
			t.Errorf("%s: segmento ATM ausente/duplicado (%d ocorrências)", tc.name, count)
		}
		if tc.truncado && !strings.Contains(normalized, "...") {
			t.Errorf("%s: corte do conteúdo variável não tem reticências visíveis", tc.name)
		}

		words := pdfWords(t, pdfPath)
		layout := montarLayoutPagina(doc)
		descLines := renderer.medirLinhas(descricao, bodyRight()-bodyLeft()-3, valueSizePt)
		contentWidth := bodyRight() - bodyLeft() - 2*cm(fieldTextInsetCM)
		content := renderer.selecionarConteudoComplementar(doc)
		contentLines := renderer.medirLinhas(content, contentWidth, complementarySizePt)
		allocation := calcularAlocacaoTexto(layout, doc, descLines, contentLines)
		assertGridAnchors(t, words, allocation.shiftCM, layout)
		if tc.descricao != "" && allocation.shiftCM < complementaryLineStepCM {
			t.Errorf("%s: descrição longa não deslocou o bloco complementar: shift %.3f cm", tc.name, allocation.shiftCM)
		}
		if tc.linhasComplementares > 0 && allocation.complementaryLines != tc.linhasComplementares {
			t.Errorf("%s: orçamento de %d linhas, esperado %d", tc.name, allocation.complementaryLines, tc.linhasComplementares)
		}
		if tc.linhasComplementares > 0 {
			height := float64(allocation.complementaryLines) * complementaryLineStepCM * cmPt
			t.Logf("%s: altura/passo sem epsilon = %.17g, floor = %.0f", tc.name, height/(complementarySizePt*1.2), math.Floor(height/(complementarySizePt*1.2)))
		}
		adjusted := renderer.ajustarInformacoesComplementares(content, tc.tributos, contentWidth, complementarySizePt, allocation.complementaryLines)
		expectedLines := renderer.medirLinhas(adjusted, contentWidth, complementarySizePt)
		if expectedLines > allocation.complementaryLines || tc.linhasComplementares > 0 && expectedLines != tc.linhasComplementares {
			t.Errorf("%s: ajuste usa %d linhas, orçamento %d, esperado %d", tc.name, expectedLines, allocation.complementaryLines, tc.linhasComplementares)
		}
		// A extração separa palavras extensas quebradas entre duas linhas.
		if !strings.Contains(strings.Join(strings.Fields(text), ""), strings.Join(strings.Fields(adjusted), "")) {
			t.Errorf("%s: conteúdo complementar ajustado não aparece integralmente no PDF", tc.name)
		}
		markerIndex, lastIndex := -1, -1
		lastToken := strings.Fields(adjusted)[len(strings.Fields(adjusted))-1]
		for i, word := range words {
			if word.texto == "ComplementoATMSintetico" && markerIndex < 0 {
				markerIndex = i
			}
			if markerIndex >= 0 && word.texto == lastToken {
				lastIndex = i
			}
		}
		if markerIndex < 0 || lastIndex < markerIndex {
			t.Fatalf("%s: não foi possível localizar o marcador e o fim do complemento no PDF", tc.name)
		}
		lastContentY := 0.0
		lastLineY := -1.0
		renderedLines := 0
		ellipsisVisible := false
		for _, word := range words[markerIndex : lastIndex+1] {
			if word.xMin < gridLeftCM-0.05 || word.xMax > colXEndCM+0.05 {
				t.Errorf("%s: texto complementar fora da grade: %q x=%.2f..%.2f cm", tc.name, word.texto, word.xMin, word.xMax)
			}
			if word.yMax > lastContentY {
				lastContentY = word.yMax
			}
			if math.Abs(word.yMin-lastLineY) > 0.01 {
				renderedLines++
				lastLineY = word.yMin
			}
			ellipsisVisible = ellipsisVisible || strings.HasSuffix(word.texto, "...")
		}
		if renderedLines != expectedLines {
			t.Errorf("%s: PDF desenhou %d linhas complementares, ajuste mediu %d", tc.name, renderedLines, expectedLines)
		}
		bottom := canhotoBottomCM - folgaInfoCM
		if tc.canhoto {
			bottom = yCanhotoCM - folgaInfoCM
		}
		if lastContentY > bottom+0.02 {
			t.Errorf("%s: conteúdo complementar invade limite inferior %.2f cm (último yMax %.2f)", tc.name, bottom, lastContentY)
		}
		if tc.truncado && !ellipsisVisible {
			t.Errorf("%s: reticências não aparecem na caixa do conteúdo complementar", tc.name)
		}

		// Folio 0.10.1 emite texto Standard como strings literais Tj precedidas
		// por /F<n> <pontos> Tf; confirme o operador efetivo do marcador ASCII.
		foundSevenPoint := false
		effectiveSize := 0.0
		for offset := 0; offset < len(pdf); {
			rel := bytes.Index(pdf[offset:], []byte("stream"))
			if rel < 0 {
				break
			}
			streamPos := offset + rel
			dataStart := streamPos + len("stream")
			if dataStart < len(pdf) && pdf[dataStart] == '\r' {
				dataStart++
			}
			if dataStart < len(pdf) && pdf[dataStart] == '\n' {
				dataStart++
			}
			endRel := bytes.Index(pdf[dataStart:], []byte("endstream"))
			if endRel < 0 {
				break
			}
			end := dataStart + endRel
			startDict := bytes.LastIndex(pdf[:streamPos], []byte("<<"))
			if startDict >= 0 && bytes.Contains(pdf[startDict:streamPos], []byte("/FlateDecode")) {
				zr, zerr := zlib.NewReader(bytes.NewReader(pdf[dataStart:end]))
				if zerr == nil {
					decoded, readErr := io.ReadAll(zr)
					_ = zr.Close()
					stream := string(decoded)
					markerPos := strings.Index(stream, "ComplementoATMSintetico")
					if readErr == nil && markerPos >= 0 {
						literalStart := strings.LastIndex(stream[:markerPos], "(")
						literalEnd := strings.Index(stream[markerPos:], ") Tj")
						btPos := -1
						if literalStart >= 0 && literalEnd >= 0 {
							btPos = strings.LastIndex(stream[:literalStart], "BT")
						}
						tfRel := -1
						if btPos >= 0 {
							tfRel = strings.LastIndex(stream[btPos:literalStart], " Tf")
						}
						if tfRel >= 0 {
							tfPos := btPos + tfRel
							lineStart := strings.LastIndex(stream[:tfPos], "\n") + 1
							operands := strings.Fields(stream[lineStart:tfPos])
							if len(operands) >= 2 {
								size, parseErr := strconv.ParseFloat(operands[len(operands)-1], 64)
								if parseErr == nil {
									effectiveSize = size
									foundSevenPoint = size == 7.0
								}
							}
						}
					}
				}
			}
			offset = end + len("endstream")
		}
		if !foundSevenPoint {
			t.Errorf("%s: operador Tf associado a ComplementoATMSintetico não comprova 7 pt", tc.name)
		}
		t.Logf("%s: complemento %d/%d linhas, orçamento %d; yMax %.3f cm, limite %.3f cm; marcador Tf %.1f pt", tc.name, renderedLines, expectedLines, allocation.complementaryLines, lastContentY, bottom, effectiveSize)
	}
}

// --- Testes de regressão: fallbackTraco e IBS/CBS vazio ---

func TestRenderer_FallbackTraco(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", "-"},
		{"   ", "-"},
		{"\t\n", "-"},
		{"-", "-"},
		{"- / -", "- / -"},
		{"SP", "SP"},
		{"  SP  ", "  SP  "},
		{"100,00", "100,00"},
	}
	for _, tc := range tests {
		got := fallbackTraco(tc.input)
		if got != tc.expected {
			t.Errorf("fallbackTraco(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestRenderer_IBSCBSEmptyFields(t *testing.T) {
	// Constrói um DocumentoDanfse mínimo com IBS/CBS visível e campos vazios.
	doc := presentation.DocumentoDanfse{
		Cabecalho: presentation.DadosCabecalho{
			Municipio:        "São Paulo",
			UF:               "SP",
			AmbienteGerador:  "Emissor de teste",
			TipoAmbiente:     "Homologação",
			ExibicaoDescServ: "Serviço de teste",
		},
		Acesso: presentation.DadosAcesso{
			ChaveAcesso:         "35260800000000000000000000000000001234567890",
			CodigoQR:            "https://exemplo/qr?token=abc",
			NumeroNFSe:          "1",
			Competencia:         "08/2025",
			DataHoraEmissaoNFSe: "2025-08-01T10:00:00",
			NumeroDPS:           "1",
			SerieDPS:            "1",
			DataHoraEmissaoDPS:  "2025-08-01T09:00:00",
		},
		Partes: presentation.DadosPartes{
			Emitente: presentation.SecaoParte{
				Titulo:             "EMITENTE",
				CNPJCPFNIF:         "12345678000199",
				InscricaoMunicipal: "1234567",
				Nome:               "PRESTADOR DE TESTE LTDA",
				MunicipioUF:        "São Paulo/SP",
			},
			Tomador: presentation.SecaoParte{
				Titulo:      "TOMADOR",
				CNPJCPFNIF:  "99887766000155",
				Nome:        "TOMADOR DE TESTE LTDA",
				MunicipioUF: "São Paulo/SP",
				Visivel:     true,
			},
			Destinatario: presentation.SecaoParte{
				Titulo:      "DESTINATÁRIO",
				CNPJCPFNIF:  "99887766000155",
				Nome:        "TOMADOR DE TESTE LTDA",
				MunicipioUF: "São Paulo/SP",
				Visivel:     true,
			},
		},
		Servico: presentation.DadosServico{
			CodigoNBS:        "999999",
			LocalPrestacaoUF: "BR",
			DescServ:         "Serviço de teste para validação de placeholders",
		},
		Tributacoes: struct {
			Municipal presentation.DadosTributacaoMunicipal
			Federal   presentation.DadosTributacaoFederal
			IBSCBS    presentation.DadosTributacaoIBSCBS
		}{
			Municipal: presentation.DadosTributacaoMunicipal{
				Visivel: true,
			},
			Federal: presentation.DadosTributacaoFederal{
				Visivel: true,
			},
			IBSCBS: presentation.DadosTributacaoIBSCBS{
				Visivel: true,
				// Todos os campos intencionalmente vazios para testar fallback "-"
			},
		},
		Totais: presentation.DadosTotais{
			ValorOperacaoServico: "100,00",
			ValorLiquido:         "100,00",
		},
		InformacoesComplementares: presentation.DadosInformacoesComplementares{
			Conteudo:      "",
			LinhaTributos: "Totais aproximados dos Tributos: -",
		},
		Canhoto: presentation.DadosCanhoto{
			Visivel: false,
		},
	}

	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}

	pdf, err := renderer.Renderizar(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}

	// Validação básica do PDF
	assertPDFBasic(t, pdf)
	pdfPath := writePDFToTempDir(t, "ibs_cbs_empty.pdf", pdf)
	assertPDFPageCount(t, pdfPath)

	// Quando pdftotext estiver disponível, verificar que o cabeçalho
	// "TRIBUTAÇÃO IBS / CBS" aparece e que há pelo menos um "-" no texto.
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext indisponível — pulando verificação textual")
	}
	text := pdfText(t, pdfPath)

	if !strings.Contains(text, "TRIBUTAÇÃO IBS / CBS") {
		t.Error("PDF não contém o cabeçalho 'TRIBUTAÇÃO IBS / CBS'")
	}

	// Não contamos hífens globalmente; apenas verificamos que pelo menos
	// alguns rótulos/valores "-" estão presentes na seção IBS/CBS.
	// A seção IBS/CBS tem muitos campos vazios; basta confirmar que há
	// mais de um "-" no texto extraído.
	hyphenCount := strings.Count(text, "-")
	if hyphenCount < 2 {
		t.Errorf("esperado pelo menos 2 hífens (placeholders) no texto extraído, got %d", hyphenCount)
	}
}

// --- Testes unitarios para combinarConteudoComplementar ---

func TestRenderer_CombinarConteudoComplementarVazioRetornaTributos(t *testing.T) {
	linhaTributos := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 100,00; Estaduais: R$ 50,00; Municipais: R$ 25,00;"
	got := combinarConteudoComplementar("", linhaTributos)
	if got != linhaTributos {
		t.Fatalf("conteudo vazio deveria retornar apenas tributos, obteve: %q", got)
	}
}

func TestRenderer_CombinarConteudoComplementarJaContemTributosNaoDuplica(t *testing.T) {
	linhaTributos := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 100,00; Estaduais: R$ 50,00; Municipais: R$ 25,00;"
	conteudo := "Informacao complementar | Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 100,00; Estaduais: R$ 50,00; Municipais: R$ 25,00;"
	got := combinarConteudoComplementar(conteudo, linhaTributos)
	if got != conteudo {
		t.Fatalf("conteudo ja com tributos nao deveria duplicar, obteve: %q", got)
	}
}

func TestRenderer_CombinarConteudoComplementarSemTributosAnexaSeparador(t *testing.T) {
	linhaTributos := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 100,00; Estaduais: R$ 50,00; Municipais: R$ 25,00;"
	conteudo := "Informacao complementar"
	got := combinarConteudoComplementar(conteudo, linhaTributos)
	expected := conteudo + " | " + linhaTributos
	if got != expected {
		t.Fatalf("conteudo sem tributos deveria anexar ' | ' + tributos, obteve: %q, esperado: %q", got, expected)
	}
}

func TestRenderer_PisCofinsHidden_ExibirPisCofinsFalse(t *testing.T) {
	doc := presentation.DocumentoDanfse{
		Cabecalho: presentation.DadosCabecalho{
			Municipio:        "São Paulo",
			UF:               "SP",
			AmbienteGerador:  "Emissor de teste",
			TipoAmbiente:     "Homologação",
			ExibicaoDescServ: "Serviço de teste",
		},
		Acesso: presentation.DadosAcesso{
			ChaveAcesso:         "35260800000000000000000000000000001234567890",
			CodigoQR:            "https://exemplo/qr?token=abc",
			NumeroNFSe:          "1",
			Competencia:         "01/2027",
			DataHoraEmissaoNFSe: "2027-01-15T10:00:00",
			NumeroDPS:           "1",
			SerieDPS:            "1",
			DataHoraEmissaoDPS:  "2027-01-15T09:00:00",
		},
		Partes: presentation.DadosPartes{
			Emitente: presentation.SecaoParte{
				Titulo:             "EMITENTE",
				CNPJCPFNIF:         "12345678000199",
				InscricaoMunicipal: "1234567",
				Nome:               "PRESTADOR DE TESTE LTDA",
				MunicipioUF:        "São Paulo/SP",
			},
			Tomador: presentation.SecaoParte{
				Titulo:      "TOMADOR",
				CNPJCPFNIF:  "99887766000155",
				Nome:        "TOMADOR DE TESTE LTDA",
				MunicipioUF: "São Paulo/SP",
				Visivel:     true,
			},
			Destinatario: presentation.SecaoParte{Visivel: false},
		},
		Servico: presentation.DadosServico{
			CodigoNBS:        "999999",
			LocalPrestacaoUF: "BR",
			DescServ:         "Serviço de teste",
		},
		Tributacoes: struct {
			Municipal presentation.DadosTributacaoMunicipal
			Federal   presentation.DadosTributacaoFederal
			IBSCBS    presentation.DadosTributacaoIBSCBS
		}{
			Municipal: presentation.DadosTributacaoMunicipal{Visivel: true},
			Federal: presentation.DadosTributacaoFederal{
				Visivel:          true,
				ExibirPisCofins:  false,
				IRRF:             "R$ 50,00",
				ContribPrevidRet: "R$ 100,00",
				ContribSocRet:    "R$ 60,00",
				PISDebito:        "R$ 0,00",
				COFINSDebito:     "R$ 0,00",
				DescContribRet:   "Retido na Fonte",
			},
			IBSCBS: presentation.DadosTributacaoIBSCBS{Visivel: true},
		},
		Totais: presentation.DadosTotais{
			ValorOperacaoServico: "100,00",
			ValorLiquido:         "100,00",
		},
		InformacoesComplementares: presentation.DadosInformacoesComplementares{
			Conteudo:      "",
			LinhaTributos: "Totais aproximados dos Tributos: -",
		},
		Canhoto: presentation.DadosCanhoto{Visivel: false},
	}

	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}

	pdf, err := renderer.Renderizar(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}

	assertPDFBasic(t, pdf)
	pdfPath := writePDFToTempDir(t, "pis_cofins_hidden.pdf", pdf)
	assertPDFPageCount(t, pdfPath)

	// Quando ExibirPisCofins=false, os rótulos "PIS - Débito" e "COFINS - Débito"
	// NÃO devem aparecer no texto extraído do PDF.
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext indisponível — pulando verificação textual")
	}
	text := pdfText(t, pdfPath)

	if strings.Contains(text, "PIS - Débito") {
		t.Error("PDF contém 'PIS - Débito' quando ExibirPisCofins=false")
	}
	if strings.Contains(text, "COFINS - Débito") {
		t.Error("PDF contém 'COFINS - Débito' quando ExibirPisCofins=false")
	}
}
