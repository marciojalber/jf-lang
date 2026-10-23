// Informações básicas do aplicativo
export {
    App {
        Name    "Portal PMF"
        Since   "2016"
        Home    "App.Home"
    }

    // Módulos e páginas das páginas
    Modulos {
        App {
            Titulo      "App"
            Icone       "app"
            Descricao   "Módulo para navegação básica no sistema"
            Navegar     sim
            Pages       {
                Home {
                    Titulo "Página inicial"
                    Modulo "App"
                }

                Login {
                    Titulo "Login"
                    Modulo "App"
                }
            }
        }

        BI {
            Titulo      "BI"
            Icone       "dashboard"
            Descricao   "Informações estratégicas consolidadas"
            Navegar     sim
            Pages       {
            }
        }

        Capacitacao {
            Titulo      "Capacitação"
            Icone       "education"
            Descricao   "Cursos, treinamentos e materiais didáticos"
            Navegar     sim
            Pages       {
                Aluno {
                    Titulo      "Aluno"
                    Icones      "subscribed"
                    Descricao   "Listar cursos, ver minhas inscrições e realizar curso"
                }

                Catalogo {
                    Titulo      "Catálogo"
                    Icones      "list"
                    Descricao   "Catálogo de cursos"
                }

                PDI {
                    Titulo      "Monitor PDI"
                    Icones      "list-plus"
                    Descricao   "Monitorar pontos para fins de PDI"
                }

                Showcase {
                    Titulo      "Showcase"
                    Icones      "dashboard"
                    Descricao   "Showcase de componentes"
                }
            }
        }

        Dev {
            Titulo      "Ambiente do Desenvolvedor"
            Icone       "code"
            Descricao   "Ambiente do desenvolvedor"
            Navegar     sim
            Pages       {
            }
        }

        PGD {
            Titulo      "PGD"
            Icone       "increase_performance"
            Descricao   "Programa de Gestão do Desempenho"
            Navegar     sim
            Pages       {
            }
        }
    }
}
