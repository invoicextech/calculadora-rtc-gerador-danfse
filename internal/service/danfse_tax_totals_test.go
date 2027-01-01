package service

import (
	"danfse-service/internal/domain/models"
	"encoding/xml"
	"testing"
)

func TestMontarLinhaTotaisTributos_Monetario(t *testing.T) {
	nota := &models.NFSe{
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{
				InfDPS: models.InfDPS{
					Valores: models.ValoresDPS{
						Trib: models.Trib{
							TotTrib: models.TotTrib{
								VTotTrib: &models.VTotTrib{
									VTotTribFed: 150.00,
									VTotTribEst: 80.00,
									VTotTribMun: 50.00,
								},
							},
						},
					},
				},
			},
		},
	}

	got := montarLinhaTotaisTributos(nota)
	want := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 150,00; Estaduais: R$ 80,00; Municipais: R$ 50,00;"
	if got != want {
		t.Fatalf("monetario: esperado %q, obtido %q", want, got)
	}
}

func TestMontarLinhaTotaisTributos_MonetarioComValoresGrandes(t *testing.T) {
	nota := &models.NFSe{
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{
				InfDPS: models.InfDPS{
					Valores: models.ValoresDPS{
						Trib: models.Trib{
							TotTrib: models.TotTrib{
								VTotTrib: &models.VTotTrib{
									VTotTribFed: 1234.56,
									VTotTribEst: 98765.43,
									VTotTribMun: 0,
								},
							},
						},
					},
				},
			},
		},
	}

	got := montarLinhaTotaisTributos(nota)
	want := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 1.234,56; Estaduais: R$ 98.765,43; Municipais: R$ 0,00;"
	if got != want {
		t.Fatalf("monetario grande: esperado %q, obtido %q", want, got)
	}
}

func TestMontarLinhaTotaisTributos_PorcentagemFallback(t *testing.T) {
	nota := &models.NFSe{
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{
				InfDPS: models.InfDPS{
					Valores: models.ValoresDPS{
						Trib: models.Trib{
							TotTrib: models.TotTrib{
								VTotTrib: nil,
								PTotTrib: &models.PTotTrib{
									PTotTribFed: 5.50,
									PTotTribEst: 7.25,
									PTotTribMun: 2.00,
								},
							},
						},
					},
				},
			},
		},
	}

	got := montarLinhaTotaisTributos(nota)
	want := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: 5,50%; Estaduais: 7,25%; Municipais: 2,00%;"
	if got != want {
		t.Fatalf("porcentagem: esperado %q, obtido %q", want, got)
	}
}

func TestMontarLinhaTotaisTributos_EmptyFallback(t *testing.T) {
	nota := &models.NFSe{
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{
				InfDPS: models.InfDPS{
					Valores: models.ValoresDPS{
						Trib: models.Trib{
							TotTrib: models.TotTrib{},
						},
					},
				},
			},
		},
	}

	got := montarLinhaTotaisTributos(nota)
	want := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: -; Estaduais: -; Municipais: -;"
	if got != want {
		t.Fatalf("vazio: esperado %q, obtido %q", want, got)
	}
	// Each XML case proves both decoder presence and rendered output for zero,
	// indicator-without-estimate and the zero percentage unit.
	cases := []struct {
		name, input, want string
	}{
		{"monetario zero presente", `<totTrib><vTotTrib><vTotTribFed>0</vTotTribFed><vTotTribEst>0</vTotTribEst><vTotTribMun>0</vTotTribMun></vTotTrib></totTrib>`, "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 0,00; Estaduais: R$ 0,00; Municipais: R$ 0,00;"},
		{"percentual zero presente", `<totTrib><pTotTrib><pTotTribFed>0</pTotTribFed><pTotTribEst>0</pTotTribEst><pTotTribMun>0</pTotTribMun></pTotTrib></totTrib>`, "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: 0,00%; Estaduais: 0,00%; Municipais: 0,00%;"},
		{"percentuais preservados", `<totTrib><pTotTrib><pTotTribFed>13.45</pTotTribFed><pTotTribEst>0</pTotTribEst><pTotTribMun>5</pTotTribMun></pTotTrib></totTrib>`, "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: 13,45%; Estaduais: 0,00%; Municipais: 5,00%;"},
		{"indicador sem estimativa", `<totTrib><indTotTrib>0</indTotTrib></totTrib>`, "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: -; Estaduais: -; Municipais: -;"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var decoded models.TotTrib
			if err := xml.Unmarshal([]byte(tc.input), &decoded); err != nil {
				t.Fatal(err)
			}
			switch {
			case decoded.VTotTrib == nil && tc.name == "monetario zero presente":
				t.Fatal("vTotTrib explicitamente zero perdeu presença no decoder")
			case decoded.PTotTrib == nil && (tc.name == "percentual zero presente" || tc.name == "percentuais preservados"):
				t.Fatal("pTotTrib perdeu presença no decoder")
			case tc.name == "indicador sem estimativa" && (decoded.IndTotTrib == nil || *decoded.IndTotTrib != 0):
				t.Fatal("indTotTrib=0 perdeu presença no decoder")
			}
			nota.InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib = decoded
			if got := montarLinhaTotaisTributos(nota); got != tc.want {
				t.Fatalf("esperado %q, obtido %q", tc.want, got)
			}
		})
	}
	zero := 0.0
	nota.InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib = models.TotTrib{PTotTribSN: &zero}
	got = montarLinhaTotaisTributos(nota)
	want = "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Simples Nacional: 0,00%;"
	if got != want {
		t.Fatalf("Simples zero presente: esperado %q, obtido %q", want, got)
	}
	if err := xml.Unmarshal([]byte(`<totTrib><pTotTribSN>6.00</pTotTribSN></totTrib>`), &nota.InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib); err != nil {
		t.Fatal(err)
	}
	got = montarLinhaTotaisTributos(nota)
	want = "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Simples Nacional: 6,00%;"
	if got != want {
		t.Fatalf("Simples decoder: esperado %q, obtido %q", want, got)
	}
}

func TestMontarLinhaTotaisTributos_MixedZeroPositive(t *testing.T) {
	nota := &models.NFSe{
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{
				InfDPS: models.InfDPS{
					Valores: models.ValoresDPS{
						Trib: models.Trib{
							TotTrib: models.TotTrib{
								VTotTrib: &models.VTotTrib{VTotTribMun: 25},
								PTotTrib: &models.PTotTrib{
									PTotTribFed: 10.00,
									PTotTribEst: 0,
									PTotTribMun: 0,
								},
							},
						},
					},
				},
			},
		},
	}

	// Compatibilidade: embora concorrente com percentual e não-XSD-válido,
	// alternativa monetária presente prevalece, mantendo as parcelas zeradas.
	got := montarLinhaTotaisTributos(nota)
	want := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 0,00; Estaduais: R$ 0,00; Municipais: R$ 25,00;"
	if got != want {
		t.Fatalf("mix zero/positive: esperado %q, obtido %q", want, got)
	}
}

func TestMontarLinhaTotaisTributos_PorcentagemSomenteUm(t *testing.T) {
	nota := &models.NFSe{
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{
				InfDPS: models.InfDPS{
					Valores: models.ValoresDPS{
						Trib: models.Trib{
							TotTrib: models.TotTrib{
								VTotTrib: nil,
								PTotTrib: &models.PTotTrib{
									PTotTribFed: 0,
									PTotTribEst: 0,
									PTotTribMun: 15.50,
								},
							},
						},
					},
				},
			},
		},
	}

	got := montarLinhaTotaisTributos(nota)
	want := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: 0,00%; Estaduais: 0,00%; Municipais: 15,50%;"
	if got != want {
		t.Fatalf("porcentagem um: esperado %q, obtido %q", want, got)
	}
}

func TestMontarLinhaTotaisTributos_MonetarioPrecendePorcentagem(t *testing.T) {
	nota := &models.NFSe{
		InfNFSe: models.InfNFSe{
			DPS: models.DPS{
				InfDPS: models.InfDPS{
					Valores: models.ValoresDPS{
						Trib: models.Trib{
							TotTrib: models.TotTrib{
								VTotTrib: &models.VTotTrib{
									VTotTribFed: 100.00,
									VTotTribEst: 50.00,
									VTotTribMun: 25.00,
								},
								PTotTrib: &models.PTotTrib{
									PTotTribFed: 10.00,
									PTotTribEst: 5.00,
									PTotTribMun: 2.50,
								},
							},
						},
					},
				},
			},
		},
	}

	if got := montarLinhaTotaisTributos(nota); got != "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 100,00; Estaduais: R$ 50,00; Municipais: R$ 25,00;" {
		t.Fatalf("precedencia monetario positivo: obtido %q", got)
	}
	// Mesmo com a alternativa percentual positiva concorrente (não-XSD-válida),
	// a alternativa monetária presente prevalece, inclusive com todos os valores zero.
	nota.InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib.VTotTrib = &models.VTotTrib{}
	got := montarLinhaTotaisTributos(nota)
	want := "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 0,00; Estaduais: R$ 0,00; Municipais: R$ 0,00;"
	if got != want {
		t.Fatalf("precedencia monetario: esperado %q, obtido %q", want, got)
	}
}
