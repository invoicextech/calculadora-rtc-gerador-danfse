# Changelog

As mudanças notáveis deste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/).

## [Unreleased]

## [1.0.1] - 2026-11-27

### Corrigido

- Restauração de 47 municípios ausentes no catálogo, incluindo nomes com apóstrofo. (#14)
- Exibição das descrições dos benefícios municipais, sem marcadores indevidos. (#15)
- Leitura das informações adicionais da NFS-e e ajuste da apresentação das informações complementares no DANFSe. (#13)
- Exibição da descrição da opção 3 do regime de apuração do Simples Nacional. (#12)
- Identificação e dados do prestador conforme seu papel na DPS, sem misturá-los indevidamente com os do emitente. (#8)
- Formatação de CPF, CNPJ e NIF conforme sua origem e exibição de endereços no exterior. (#9)
- Formatação de município e UF e identificação do ambiente gerador no cabeçalho. (#4)
- Preservação de conteúdo CDATA na sanitização do XML. (#6)
- Leitura de campos de finalidade, classificação tributária e ajustes de base previstos no leiaute NT009. (#11)
- Exibição das deduções municipais recebidas, inclusive valores zerados. (#10)
- Inclusão indevida de deduções municipais no demonstrativo de exclusões e reduções da base de IBS/CBS. (#7)
- Exibição dos totais de tributos conforme os valores ou percentuais informados, inclusive zero e Simples Nacional. (#3)
- Mapeamento da situação da NFS-e (`cStat`). (#5)
