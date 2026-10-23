export {
  Curso {
    titulo              "Teste"
    horarioSemExercicio nao
    periodoRealizacao   vazio
    dataRealizacao      "2026-11-02"
    horaIni             "19:00"
    horaFim             "22:00"
    dtIniInscricoes     "2026-10-26"
    dtFimInscricoes     "2026-11-01"
    hrFimInscricoes     vazio
    totalVagas          500
    cargaHoraria        3
    linkSalaVirtual     "https://teams.microsoft.com.br/salaVirtual"
    prazoCiencia        "2026-11-30"
    nomeArquivoDownload "teste"
  }

  AvaliacaoReacao {
    textoAbertura @html{
      @centro {
        @paragrafo {
          @negrito {
            Aspectos conceituais da Fibromialgia:
            enfoque clínico e social da enfermidade
          }
          Dr. Rafael Navarrete Fernandez @nl
          Reumatologista, Mestre em doenças infecciosas,
          Coordenador da Comissão da Dor Sociedade Brasileira de
          Reumatologia
        }
        
        @sep
        
        @paragrafo {
          @negrito {
            Dor crônica nas fibromialgias:
            avaliação clínica, funcionalidade e repercussões na
            capacidade laborativa.
          }
          Dr. Antônio Techy @nl
          Médico especialista em Reumatologia, Clínica Médica e Medicina do Trabalho. Médico aposentado do INSS
        }
        
        @sep

        @paragrafo {
          @negrito {
            Avaliação Biopsicosocial no contexto da Lei nº 15.176/2025
            e a inclusão no mercado de trabalho
          }
          Dra. Lailah Vasconcelos de Oliveira Vilela @nl
          Médica e Auditora Fiscal do Ministério do Trabalho
        }
        
        @sep
        
        @paragrafo {
          @negrito {
            Desafios da implementação da Lei nº 15.176/2025
            e fortalecimento da atenção à fibromialgia no
            Sistema Único de Saúde
          }
          Dra. Gabriela Alves de Oliveira Hidalgo @nl
          Médica e Coordenadora de projetos do Ministério da Saúde
        }
        
        @sep
        
        @paragrafo {
          @negrito {
            A influência das condições de vida na funcionalidade
            e na participação social dos sujeitos de direitos
          }
          Dra. Anita Nascimento Martins de Oliveira @nl
          Assistente Social INSS
        }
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
