@sql{
  CREATE TABLE `avaliacao_definicao` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID'
  );

  /**
   * CRIAÇÃO DAS TABELAS
  CREATE TABLE `avaliacao_definicao` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCurso` int(10) unsigned NOT NULL COMMENT 'ID do curso',
    `titulo` varchar(100) NOT NULL COMMENT 'Título da avaliação',
    `totalQuestoes` tinyint(2) DEFAULT NULL COMMENT 'Total de questões',
    `respostasPorModulo` tinyint(1) unsigned NOT NULL COMMENT 'Agrupar respostas por módulo?',
    `notaMinima` float(4,1) DEFAULT NULL COMMENT 'Nota mínima',
    `totTentativas` tinyint(1) NOT NULL COMMENT 'Total de tentativas permitidas'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Definições de avaliação de aprendizado';


  CREATE TABLE `avaliacao_modulo` (
    `id` int unsigned NOT NULL COMMENT 'ID',
    `idAvaliacaoDefinicao` int(10) unsigned NOT NULL COMMENT 'ID da definição',
    `nome` varchar NOT NULL COMMENT 'Nome do módulo',
    `instrucoesAvaliacao` varchar DEFAULT NULL COMMENT 'Instruções para responder a avaliação',
    `totalQuestoes` tinyint unsigned NOT NULL COMMENT 'Total de questões'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Módulos de uma avaliação';


  CREATE TABLE `avaliacao_prorrogacao` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idInscrito` int(10) unsigned NOT NULL COMMENT 'ID da inscrição',
    `dataIni` date NOT NULL COMMENT 'Data de reabertura',
    `dataFim` date NOT NULL COMMENT 'Prazo'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Reaberturas de prazo para avaliação';


  CREATE TABLE `avaliacao_questao` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idAvaliacaoDefinicao` int(10) unsigned NOT NULL COMMENT 'ID da definição',
    `idAvaliacaoModulo` int(10) unsigned DEFAULT NULL COMMENT 'ID do módulo',
    `idAvaliacaoTema` int(10) unsigned DEFAULT NULL COMMENT 'ID do tema',
    `enunciado` varchar(1500) NOT NULL COMMENT 'Enunciado da questão',
    `respostas` varchar(3000) NOT NULL COMMENT 'Opções de resposta',
    `multiplaEscolha` tinyint(1) unsigned NOT NULL COMMENT 'Questão de múltipla escolha?',
    `resposta` tinyint(1) unsigned NOT NULL COMMENT 'Resposta correta'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Questões de uma avaliação';


  CREATE TABLE `avaliacao_realizada` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCurso` int(10) unsigned NOT NULL COMMENT 'ID do curso',
    `idAvaliacaoDefinicao` int(10) unsigned NOT NULL COMMENT 'ID da definição da avaliação',
    `idInscrito` int(10) unsigned NOT NULL COMMENT 'ID da inscrição',
    `dataHoraCriacao` datetime NOT NULL COMMENT 'Data / hora da criação',
    `dataHoraConclusao` datetime NOT NULL COMMENT 'Data / hora da conclusão',
    `notaFinal` float(4,1) unsigned NOT NULL COMMENT 'Nota final'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Avaliações realizadas';


  CREATE TABLE `avaliacao_resposta` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idAvaliacaoRealizada` int(10) unsigned NOT NULL COMMENT 'ID da avaliação',
    `idQuestao` int(10) unsigned NOT NULL COMMENT 'ID da questão',
    `resposta` tinyint(1) unsigned NOT NULL COMMENT 'Resposta'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Respostas da avaliação';


  CREATE TABLE `avaliacao_tema` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idAvaliacaoDefinicao` int(10) unsigned NOT NULL COMMENT 'ID da definição',
    `idAvaliacaoModulo` int(10) unsigned NOT NULL COMMENT 'ID do módulo',
    `tema` varchar(100) NOT NULL COMMENT 'Tema',
    `totQuestoes` int(10) unsigned NOT NULL COMMENT 'Total de questões'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Temas das avaliações';


  CREATE TABLE `configuracao` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `contexto` varchar(25) NOT NULL COMMENT 'Contexto',
    `titulo` varchar(100) NOT NULL COMMENT 'Título da configuração',
    `valor` varchar(2000) NOT NULL COMMENT 'Valor da configuração'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Configurações';


  CREATE TABLE `curso` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCursoMatriz` smallint(5) unsigned DEFAULT NULL COMMENT 'ID do curso matriz',
    `titulo` varchar(250) NOT NULL COMMENT 'Título do curso',
    `nomeTurma` varchar(15) DEFAULT NULL COMMENT 'Nome da turma',
    `tipo` varchar(25) NOT NULL COMMENT 'Tipo de curso',
    `modalidade` varchar(50) NOT NULL COMMENT 'Modalidade do curso',
    `horarioSemExercicio` tinyint(1) unsigned NOT NULL COMMENT 'Checa ',
    `periodoRealizacao` varchar(150) DEFAULT NULL COMMENT 'Período de realização do curso',
    `dataRealizacao` date DEFAULT NULL COMMENT 'Data de realização',
    `horaIni` time DEFAULT NULL COMMENT 'Hora de início',
    `horaFim` time DEFAULT NULL COMMENT 'Hora fim',
    `dtIniInscricoes` date DEFAULT NULL COMMENT 'Data do início das inscrições',
    `dtFimInscricoes` date DEFAULT NULL COMMENT 'Data fim das inscrições',
    `hrFimInscricoes` time DEFAULT NULL COMMENT 'Hora fim das inscrições no último dia',
    `totalVagas` int(10) unsigned DEFAULT NULL COMMENT 'Total de vagas',
    `cargaHoraria` smallint(5) unsigned DEFAULT NULL COMMENT 'Carga horária',
    `linkSalaVirtual` varchar(500) NOT NULL COMMENT 'Link da sala virtual',
    `nomeCertificador` varchar(50) NOT NULL COMMENT 'Nome da autoridade certificadora',
    `cargoCertificador` varchar(75) NOT NULL COMMENT 'Cargo do certificador',
    `situacao` varchar(15) NOT NULL DEFAULT 'cadastrado' COMMENT 'Situação do curso',
    `prazoCiencia` date DEFAULT NULL COMMENT 'Prazo para dar ciência',
    `nomeTemplate` varchar(25) NOT NULL COMMENT 'Nome do template do certificado do aluno',
    `nomeTemplateInstrutor` varchar(25) NOT NULL COMMENT 'Nome do template do certificado do instrutor',
    `nomeArquivoDownload` varchar(250) DEFAULT NULL COMMENT 'Nome do arquivo no download',
    `txtComentarios` varchar(250) DEFAULT NULL COMMENT 'Texto dos comentários'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;


  CREATE TABLE `curso_matriz` (
    `id` smallint(10) unsigned NOT NULL COMMENT 'ID',
    `titulo` varchar(250) NOT NULL COMMENT 'Título do curso',
    `tipo` varchar(25) NOT NULL COMMENT 'Tipo de curso',
    `modalidade` varchar(50) NOT NULL COMMENT 'Modalidade do curso',
    `cargaHoraria` smallint(5) unsigned DEFAULT NULL COMMENT 'Carga horária',
    `nomeArquivoDownload` varchar(250) DEFAULT NULL COMMENT 'Nome do arquivo no download'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Cursos matriz';


  CREATE TABLE `inscrito` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCurso` int(10) unsigned NOT NULL COMMENT 'ID do curso',
    `hash` char(14) NOT NULL COMMENT 'Hash de validação',
    `siape` mediumint(8) unsigned DEFAULT NULL COMMENT 'Siape do perito',
    `cpf` bigint(11) unsigned NOT NULL COMMENT 'CPF do inscrito',
    `emailTrabalho` varchar(60) DEFAULT NULL COMMENT 'E-mail institucional',
    `telefone` bigint(11) unsigned DEFAULT NULL COMMENT 'Telefone com WhatsApp',
    `dataHoraInscricao` datetime DEFAULT NULL COMMENT 'Data / hora da inscrição',
    `conflitoLiberado` tinyint(1) unsigned NOT NULL COMMENT 'Conflito de exercício ou afastamento liberado',
    `participacaoConfirmada` tinyint(1) unsigned NOT NULL DEFAULT 0 COMMENT 'Participação confirmada?',
    `situacao` varchar(15) NOT NULL DEFAULT 'inscrito',
    `dataConclusao` date DEFAULT NULL COMMENT 'Data da conclusão',
    `dataHoraCiencia` datetime DEFAULT NULL COMMENT 'Data / hora da ciência',
    `comentarios` text DEFAULT NULL COMMENT 'Comentários',
    `sugestoes` text DEFAULT NULL COMMENT 'Sugestões'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;


  CREATE TABLE `instrutor` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCurso` int(10) unsigned NOT NULL COMMENT 'ID do curso',
    `cpf` bigint(11) unsigned NOT NULL COMMENT 'CPF do instrutor',
    `hash` char(23) NOT NULL COMMENT 'hash único',
    `periodo` varchar(50) NOT NULL COMMENT 'Período de instrutoria',
    `cargaHoraria` tinyint(3) unsigned NOT NULL COMMENT 'Carga horária'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Instrutores dos cursos';


  CREATE TABLE `liberar_inscricao` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCurso` int(10) unsigned DEFAULT NULL,
    `cpfLiberar` bigint(11) unsigned NOT NULL COMMENT 'CPF a liberar',
    `prazoInscricao` date DEFAULT NULL COMMENT 'Prazo de inscrição',
    `cpfUsuario` bigint(11) NOT NULL COMMENT 'CPF do usuário que cadastrou',
    `dataHoraCadastro` datetime DEFAULT NULL COMMENT 'CPF do usuário que cadastrou'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Peritos liberados para inscrição';


  CREATE TABLE `pdi_perito` (
    `siape` mediumint(7) unsigned NOT NULL COMMENT 'Siape do perito',
    `nome` varchar(60) NOT NULL COMMENT 'Nome',
    `iniExercicio` date DEFAULT NULL COMMENT 'Datade início do exercício',
    `prazo` date DEFAULT NULL COMMENT 'Prazo final',
    `totPontos` smallint(5) unsigned NOT NULL DEFAULT 0 COMMENT 'Total de pontos'
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Peritos no PDI';


  CREATE TABLE `pdi_tarefa` (
    `protocolo` bigint(20) NOT NULL,
    `siape` mediumint(7) NOT NULL,
    `dataConclusao` date NOT NULL COMMENT 'Data da conclusão'
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Tarefas';


  CREATE TABLE `reacao_definicao` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCurso` int(10) unsigned NOT NULL COMMENT 'ID do curso',
    `textoAbertura` text NOT NULL COMMENT 'Texto de abertura',
    `instrutores` varchar(4000) DEFAULT NULL COMMENT 'Instrutores'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Definições de avaliação de reação';


  CREATE TABLE `reacao_quesito` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idReacaoDefinicao` int(10) unsigned NOT NULL COMMENT 'ID da definição',
    `quesito` varchar(100) NOT NULL COMMENT 'Quesito',
    `criterios` varchar(1000) NOT NULL COMMENT 'Critérios',
    `opcoesRespostaObjetiva` varchar(150) NOT NULL DEFAULT '[]' COMMENT 'Opções da resposta objetiva',
    `textoOpcaoNA` varchar(20) DEFAULT NULL,
    `textoRespostaSubjetiva` varchar(150) DEFAULT NULL COMMENT 'Texto da caixa da resposta subjetiva',
    `tamanhoRespostaSubjetiva` smallint(5) unsigned NOT NULL COMMENT 'Tamanho resposta subjetiva'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Templates de reação';


  CREATE TABLE `reacao_realizada` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCurso` int(10) unsigned NOT NULL COMMENT 'ID do curso',
    `idReacaoDefinicao` int(10) unsigned NOT NULL COMMENT 'ID da definição da reação',
    `idInscrito` int(10) unsigned NOT NULL COMMENT 'ID da inscrição',
    `dataHoraCriacao` datetime NOT NULL COMMENT 'Data / hora da criação'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Reações realizadas';


  CREATE TABLE `reacao_resposta` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idReacaoRealizada` int(10) unsigned NOT NULL COMMENT 'ID da definição',
    `idReacaoQuesito` int(10) unsigned NOT NULL COMMENT 'ID da reação',
    `respostaObjetiva` tinyint(1) DEFAULT NULL COMMENT 'Resposta objetiva',
    `respostaSubjetiva` text DEFAULT NULL COMMENT 'Resposta subjetiva'
  ) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Respostas das reações';


  CREATE TABLE `registro_presenca` (
    `id` int(10) unsigned NOT NULL COMMENT 'ID',
    `idCurso` int(10) unsigned NOT NULL COMMENT 'ID do curso',
    `idInscrito` int(10) unsigned DEFAULT NULL COMMENT 'ID do inscrito',
    `email` varchar(60) NOT NULL COMMENT 'E-mail',
    `cpfUsuario` bigint(11) unsigned NOT NULL COMMENT 'CPF do usuário',
    `dataHoraRegistro` datetime NOT NULL COMMENT 'Data / hora do registro',
    `ultimaAtualizacao` datetime NOT NULL COMMENT 'Data / hora da última atualizçaão'
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Lista de presença';
   */
}