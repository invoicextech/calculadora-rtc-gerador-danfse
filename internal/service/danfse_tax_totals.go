package service

import (
	"danfse-service/internal/domain/models"
	"danfse-service/internal/domain/presentation"
	"fmt"
)

// montarLinhaTotaisTributos gera a linha fixa de totais aproximados de tributos
// conforme Lei nº 12.741/2012. A prioridade é pela presença: monetário,
// percentual, Simples Nacional e então ausência/indicador sem estimativa.
// Choice concorrente não-XSD-válido preserva por compatibilidade a prioridade
// histórica entre monetário e percentual; não se valida cardinalidade aqui.
func montarLinhaTotaisTributos(nota *models.NFSe) string {
	totaisTributos := nota.InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib
	if totaisTributos.VTotTrib != nil {
		valorFederal := totaisTributos.VTotTrib.VTotTribFed
		valorEstadual := totaisTributos.VTotTrib.VTotTribEst
		valorMunicipal := totaisTributos.VTotTrib.VTotTribMun
		return fmt.Sprintf(
			"Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: %s; Estaduais: %s; Municipais: %s;",
			presentation.FormatarMoeda(valorFederal),
			presentation.FormatarMoeda(valorEstadual),
			presentation.FormatarMoeda(valorMunicipal),
		)
	}
	if totaisTributos.PTotTrib != nil {
		percentualFederal := totaisTributos.PTotTrib.PTotTribFed
		percentualEstadual := totaisTributos.PTotTrib.PTotTribEst
		percentualMunicipal := totaisTributos.PTotTrib.PTotTribMun

		return fmt.Sprintf(
			"Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: %s; Estaduais: %s; Municipais: %s;",
			presentation.FormatarPercentual(percentualFederal),
			presentation.FormatarPercentual(percentualEstadual),
			presentation.FormatarPercentual(percentualMunicipal),
		)
	}
	if totaisTributos.PTotTribSN != nil {
		return fmt.Sprintf("Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Simples Nacional: %s;", presentation.FormatarPercentual(*totaisTributos.PTotTribSN))
	}
	return "Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: -; Estaduais: -; Municipais: -;"
}
