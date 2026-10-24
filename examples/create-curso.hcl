exportar {
  Curso {
    titulo              "Teste"
    horarioSemExercicio nao
    periodoRealizacao   vazio
    dataRealizacao      @data{"02/11/2026"}
    horaIni             "19:00"
    horaFim             "22:00"
    dtIniInscricoes     @data{"26/10/2026"}
    dtFimInscricoes     @data{"01/11/2026"}
    hrFimInscricoes     vazio
    totalVagas          500
    cargaHoraria        3
    linkSalaVirtual     "https://teams.microsoft.com.br/salaVirtual"
    prazoCiencia        @data{"30/11/2026"}
    nomeArquivoDownload "teste"
  }

  AvaliacaoReacao {
    textoAbertura @formatar{
      @centr {
        @lin.negri.maius{
          Aspectos conceituais da Fibromialgia:
          enfoque clínico e social da enfermidade}
        @lin{Dr. Rafael Navarrete Fernandez}
        @lin{
          Reumatologista, Mestre em doenças infecciosas,
          Coordenador da Comissão da Dor Sociedade Brasileira de
          Reumatologia}
        
        @lin;
        
        @lin.negri.maius{
          Dor crônica nas fibromialgias:
          avaliação clínica, funcionalidade e repercussões na
          capacidade laborativa.}
        @lin{Dr. Antônio Techy}
        @lin{
          Médico especialista em Reumatologia,
          Clínica Médica e Medicina do Trabalho.
          Médico aposentado do INSS}
        
        @lin

        @lin.negrito.maiusc{
          Avaliação Biopsicosocial no contexto da Lei nº 15.176/2025
          e a inclusão no mercado de trabalho}
        @lin{Dra. Lailah Vasconcelos de Oliveira Vilela}
        @lin{Médica e Auditora Fiscal do Ministério do Trabalho}
        
        @lin
        
        @lin.negrito.maiusc{
          Desafios da implementação da Lei nº 15.176/2025
          e fortalecimento da atenção à fibromialgia no
          Sistema Único de Saúde}
        @lin{Dra. Gabriela Alves de Oliveira Hidalgo}
        @lin{
          Médica e Coordenadora de projetos do Ministério da Saúde}
        
        @lin
        
        @lin.negrito.maiusc{
          A influência das condições de vida na funcionalidade
          e na participação social dos sujeitos de direitos}
        @lin{Dra. Anita Nascimento Martins de Oliveira}
        @lin{Assistente Social INSS}
      }
    }
  }
}

/*
// Definir modelos
definir QUESITO_OBJETIVO {
  opcoes          [
      `Ruim`, `Regular`,  `Bom`
      `Ótimo`, `Excelente`
  ]
}

definir QUESITO_SUBJETIVO {
  assunto         `Respostas qualitativas`
  maxCaracteres   150
}


// Exportar dados
exportar {
  CURSO   1
  CURSO2  `abc`
}

exportar {
  CURSO {
      titulo          'Teste com "aspas"'
      totVagas        2000
  }

  REACAO {
      textoAbertura   ``
  }
}

exportar QUESITOS [
  QUESITO_OBJETIVO {
  }

  QUESITO_SUBJETIVO {
  }
]
*/
