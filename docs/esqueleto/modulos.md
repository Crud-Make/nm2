# Módulos do NM 2.0

Gerado do código da `main` em 01/12/2026 (commit `764812ca`); testes não rodados nesta conferência. É um mapa: a regra de cada módulo está na spec, o contrato em `contrato/openapi.yaml`.

Como cada coluna foi medida:

- **Arquivos Go:** `.go` sem teste em `api/internal/<módulo>/`.
- **Tabelas que escreve:** alvo de `INSERT`, `UPDATE` ou `DELETE` nos `.sql` do módulo.
- **Só lê:** aparece em `FROM` ou `JOIN` e não é escrita pelo módulo (tabela de outro dono).
- **Eventos:** nomes `entidade.fato.vN` no código do módulo (publicados ou assinados).
- **Jobs:** `Kind()` dos jobs do River.
- **Telas:** pasta em `web/src/features/` e os prefixos de `/v1/` que ela chama.

Totais: 31 módulos, 169 tabelas nas migrations, 38 pastas de tela. O agrupamento em domínios é editorial e serve aos consultores de domínio (`.claude/agents/consultor-<domínio>.md`).

## Atendimento

Receber e enviar mensagem, a caixa, mídia, chat interno, avisos e ligações. Consultor: `consultor-atendimento`.

| Módulo | Arquivos Go | Tabelas que escreve | Só lê | Jobs |
|---|---|---|---|---|
| `whatsapp` | 24 | `canais_whatsapp`, `templates_whatsapp`, `webhooks_whatsapp` | — | `whatsapp.processar`, `whatsapp.sincronizar_templates` |
| `instagram` | 12 | `canais_instagram`, `webhooks_instagram` | — | `instagram.processar` |
| `conversa` | 65 | `conversas`, `mensagens`, `notas_conversa`, `respostas_rapidas` | `agentes`, `bi_mensagens_lidas`, `canais_instagram`, `canais_whatsapp`, `consultas`, `contatos`, `processos`, `reunioes` | `conversa.falhar_presas` |
| `midia` | 20 | `midias` | — | `midia.baixar` |
| `chat` | 33 | `chat_anexos`, `chat_conversas`, `chat_mensagens`, `chat_participantes`, `chat_reacoes` | — | — |
| `aviso` | 17 | `avisos` | — | — |
| `ligacao` | 17 | `ligacoes` | `contatos`, `usuarios` | `ligacao.ouvir` |

| Módulo | Eventos |
|---|---|
| `whatsapp` | `conexao.caiu.v1`, `conexao.numero_conectado.v1` |
| `instagram` | `conexao.caiu.v1` |
| `conversa` | `conversa.agente_escolhido.v1`, `conversa.agente_trocado.v1`, `conversa.cpf_confirmado.v1`, `conversa.etiquetas_definidas.v1`, `conversa.lida.v1`, `conversa.passada.v1`, `mensagem.atualizada.v1`, `mensagem.criada.v1`, `mensagem.enviada.v1`, `mensagem.recebida.v1`, `nota.criada.v1`, `resposta_rapida.criada.v1` |
| `midia` | — |
| `chat` | `chat.pergunta_ao_agente.v1` |
| `aviso` | `aviso.aberto.v1`, `aviso.resolvido.v1` |
| `ligacao` | `ligacao.enviada.v1`, `ligacao.falhou.v1`, `ligacao.pronta.v1`, `ligacao.reprocessada.v1` |

| Tela (`web/src/features/`) | Chama em `/v1/` |
|---|---|
| `caixa-de-entrada` | `agentes`, `consultas`, `contatos`, `conversas`, `etiquetas`, `eventos`, `mensagens`, `respostas-rapidas`, `templates`, `whatsapp` |
| `respostas-rapidas` | `respostas-rapidas` |
| `templates` | `templates` |
| `chat` | `agente-interno`, `chat`, `clientes`, `usuarios` |
| `avisos` | `avisos` |
| `ligacoes` | `contatos`, `ligacoes`, `tarefas` |
| `conexoes` | `conexoes` |

## Comercial

Contatos, funil, captação de leads e marketing. Consultor: `consultor-comercial`.

| Módulo | Arquivos Go | Tabelas que escreve | Só lê | Jobs |
|---|---|---|---|---|
| `contato` | 21 | `bloqueios_contato`, `contatos`, `conversas` | `contatos_funil`, `etapas_funil` | — |
| `funil` | 17 | `contatos_funil`, `etapas_funil`, `pareceres_contato` | `clientes_contatos`, `contatos`, `conversas`, `fatos_conversa`, `mensagens`, `processos`, `usuarios` | `funil.limpar_pareceres` |
| `captacao` | 41 | `chegadas_de_lead`, `cliques_utm`, `destinos_webhook`, `entregas_webhook`, `fontes_de_lead`, `links_utm`, `origens_contato` | `contatos`, `tenants` | `webhook.entregar`, `webhook.limpar_entregas` |
| `marketing` | 15 | `conteudos_marketing`, `indicacoes` | `clientes_contatos`, `contatos`, `conversas` | — |

| Módulo | Eventos |
|---|---|
| `contato` | `contato.bloqueado.v1`, `contato.desbloqueado.v1`, `contato.lista_buscada.v1` |
| `funil` | `contato.etapa_mudou.v1` |
| `captacao` | `captacao.clique.v1`, `captacao.contato_capturado.v1`, `lead.recebido.v1` |
| `marketing` | `conteudo.conferido.v1`, `indicacao.registrada.v1` |

| Tela (`web/src/features/`) | Chama em `/v1/` |
|---|---|
| `contatos` | `contatos` |
| `funil` | `contatos`, `conversas`, `funil` |
| `captacao` | `fontes-de-lead`, `links-utm`, `publico`, `templates` |
| `formulario-publico` | `publico` |
| `webhook-de-saida` | `destinos-webhook`, `entregas-webhook` |
| `marketing` | `contatos`, `conteudos-marketing`, `indicacoes`, `marketing` |

## Agentes de IA

Os agentes de atendimento, o Caco (`orquestrador`), as propostas ao cliente (`proposta`), a base de conhecimento e as automações. Consultor: `consultor-agentes`.

| Módulo | Arquivos Go | Tabelas que escreve | Só lê | Jobs |
|---|---|---|---|---|
| `agente` | 115 | `agentes`, `agentes_numeros`, `consultas`, `consumo_ia`, `escolhas_de_agente`, `eventos_consulta`, `identidades_escritorio`, `respostas_pendentes`, `retornos`, `tetos_ia`, `travas_turno`, `turnos_agente`, `versoes_agente` | `canais_whatsapp`, `usuarios` | `agente.avisar_rascunhos`, `agente.cobrar_consultas`, `agente.consulta_respondida`, `agente.fechamento`, `agente.retorno`, `agente.turno` |
| `orquestrador` | 38 | `caco_avaliacoes`, `caco_ferramentas_feitas`, `caco_memorias`, `consultas_agente_interno`, `pedidos_agente_interno`, `pesquisas_web_caco`, `pesquisas_web_documentos`, `propostas_agente_interno` | `chat_mensagens`, `chat_participantes`, `clientes`, `usuarios` | `orquestrador.limpar` |
| `proposta` | 9 | `decisoes_orquestrador`, `propostas` | `usuarios` | `proposta.limpar` |
| `conhecimento` | 26 | `consultas_conhecimento`, `fontes_agente`, `fontes_conhecimento`, `trechos_conhecimento`, `versoes_conhecimento` | — | `conhecimento.indexar` |
| `automacao` | 48 | `disparos_tempo`, `execucoes_automacao`, `regras_automacao`, `ultimo_envio_automacao` | — | `automacao.disparar`, `automacao.executar`, `automacao.limpar_execucoes`, `automacao.retomar_aguardando`, `automacao.varrer_sem_resposta` |

| Módulo | Eventos |
|---|---|
| `agente` | `agente.desligado.v1`, `agente.identidade_publicada.v1`, `agente.ligado.v1`, `consulta.aberta.v1`, `consulta.atualizada.v1`, `consulta.fechada.v1`, `consulta.respondida.v1`, `retorno.agendado.v1`, `retorno.cancelado.v1`, `retorno.disparado.v1` |
| `orquestrador` | `agente_interno.pergunta.v1`, `agente_interno.proposta_aceita.v1`, `agente_interno.proposta_rejeitada.v1`, `agente_interno.voz_encerrada.v1` |
| `proposta` | `proposta.aprovada.v1`, `proposta.criada.v1`, `proposta.recusada.v1` |
| `conhecimento` | `conhecimento.consultado.v1`, `conhecimento.indexado.v1`, `conhecimento.situacao_mudada.v1` |
| `automacao` | `automacao.alterada.v1` |

| Tela (`web/src/features/`) | Chama em `/v1/` |
|---|---|
| `agente` | `agentes`, `atendimentos`, `conhecimento`, `identidade-escritorio`, `whatsapp` |
| `conhecimento` | `conhecimento` |
| `automacoes` | `automacoes`, `clicknm`, `destinos-webhook`, `etiquetas`, `fontes-de-lead`, `templates`, `usuarios` |
| `propostas` | `propostas` |

## Jurídico

Processos, audiências, controladoria, produção jurídica, minutas e cálculos. Consultor: `consultor-juridico`.

| Módulo | Arquivos Go | Tabelas que escreve | Só lê | Jobs |
|---|---|---|---|---|
| `processo` | 40 | `contas_email`, `leituras_movimentacao`, `movimentacoes`, `prazos`, `processos` | `clientes_contatos` | `movimentacao.avisar`, `movimentacao.ler`, `processo.avisar`, `processo.ler_emails` |
| `audiencia` | 31 | `audiencias`, `contatos_testemunha`, `itens_barema_audiencia`, `pautas_audiencia`, `testemunhas_audiencia` | `clientes`, `clientes_contatos`, `conversas`, `processos`, `usuarios` | — |
| `controladoria` | 34 | `anexos_cliente`, `clientes`, `clientes_contatos`, `itens_barema`, `itens_modelo_barema`, `modelos_barema` | `audiencias`, `contatos`, `conversas`, `midias`, `processos`, `tarefas`, `usuarios` | — |
| `producao` | 35 | `artigos_legislacao`, `documentos_producao`, `favoritos_producao`, `modelos_producao`, `normas_legislacao` | `clientes`, `processos`, `usuarios` | `legislacao.carregar` |
| `minutas` | 134 | `alteracoes_minuta`, `arquivos_minuta`, `biblioteca_compartilhamentos`, `biblioteca_itens`, `biblioteca_pastas`, `citacoes_minuta`, `conversas_minuta`, `habilidades_minuta`, `lotes_minuta`, `mensagens_conversa_minuta`, `minutas`, `modelos_peca`, `perfis_escrita`, `perfis_escrita_pecas`, `prompts_minuta`, `revisoes_peca`, `versoes_minuta` | `contatos` | `minutas.extrair`, `minutas.gerar`, `minutas.responder`, `minutas.revisar`, `minutas.transcrever` |
| `calculo` | 22 | `indices_economicos` | — | `importa-indices-bacen` |

| Módulo | Eventos |
|---|---|
| `processo` | `prazo.criado.v1`, `prazo.vencendo.v1`, `processo.consultado.v1`, `processo.ligado.v1`, `processo.parado.v1` |
| `audiencia` | `audiencia.cadastrada.v1`, `audiencia.item_barema_concluido.v1` |
| `controladoria` | `cliente.barema_atribuido.v1`, `cliente.item_barema_recebido.v1`, `cliente.pasta_criada.v1` |
| `producao` | `documento_producao.finalizado.v1`, `documento_producao.gerado.v1`, `documento_producao.protocolado.v1`, `legislacao.consultada.v1` |
| `minutas` | `minuta.alteracao_aceita.v1`, `minuta.analise.v1`, `minuta.apagada.v1`, `minuta.chat.v1`, `minuta.descartada.v1`, `minuta.exportada.v1`, `minuta.gerada.v1`, `minuta.lote_pedido.v1`, `minuta.molde_aprovado.v1`, `minuta.pedida.v1`, `minuta.roteiro_aprovado.v1` |
| `calculo` | — |

| Tela (`web/src/features/`) | Chama em `/v1/` |
|---|---|
| `processos` | `contatos`, `movimentacoes`, `prazos`, `processos` |
| `movimentacoes` | `contatos`, `movimentacoes`, `processos` |
| `audiencias` | `audiencias`, `clientes`, `documentos-producao`, `itens-barema-audiencia`, `modelos-producao`, `pautas-audiencia`, `testemunhas`, `usuarios` |
| `controladoria` | `anexos-cliente`, `clientes`, `contatos`, `conversas`, `honorarios`, `itens-barema`, `minutas`, `modelos-barema`, `processos`, `tarefas`, `usuarios` |
| `documentos` | `clientes`, `itens-barema` |
| `producao-juridica` | `clientes`, `documentos-producao`, `ia-juridica`, `legislacao`, `modelos-producao`, `processos` |
| `minutonm` | `biblioteca`, `contatos`, `documentos-minuta`, `estilo`, `eu`, `habilidades`, `legislacao`, `lotes`, `minutas`, `modelos-peca`, `perfis-escrita`, `prompts-minuta`, `revisoes`, `timbrado`, `usuarios` |
| `calculos` | `calculos`, `eu` |

## Operação

Tarefas (ClickNM), agenda, painel, BI e busca global. Consultor: `consultor-operacao`.

| Módulo | Arquivos Go | Tabelas que escreve | Só lê | Jobs |
|---|---|---|---|---|
| `tarefa` | 264 | `campos`, `campos_listas`, `campos_votos`, `checklist_itens`, `checklists`, `espacos`, `espacos_membros`, `formularios`, `formularios_envios`, `funcoes_ligadas`, `importacoes`, `importacoes_mapa`, `listas`, `metas`, `metas_alvos`, `metas_alvos_historico`, `metas_alvos_tarefas`, `metas_contador`, `metas_donos`, `metas_pastas`, `modelos_estrutura`, `modelos_status`, `paineis_resumos`, `pastas`, `sprints_config`, `status_tarefa`, `tags_tarefa`, `tarefas`, `tarefas_anexos`, `tarefas_campos_valores`, `tarefas_comentarios`, `tarefas_comentarios_reacoes`, `tarefas_dependencias`, `tarefas_estimativas`, `tarefas_historico`, `tarefas_observadores`, `tarefas_relacoes`, `tarefas_responsaveis`, `tarefas_tags`, `tempo_lancamentos`, `tipos_tarefa`, `visualizacoes`, `visualizacoes_comentarios` | `clientes_contatos`, `midias`, `testemunhas_audiencia`, `usuarios` | `tarefa.cobrar`, `tarefa.importar_clickup`, `tarefa.purgar_lixeira`, `tarefa.sprints_fechar` |
| `agenda` | 31 | `agendas_google`, `atendimentos_marcados`, `config_agendamento`, `links_agendamento`, `reunioes` | `audiencias`, `contatos`, `conversas`, `tarefas`, `usuarios` | `agenda_confirmar_agendamento` |
| `painel` | 13 | `lembretes` | `usuarios` | — |
| `bi` | 19 | `bi_mensagens_lidas`, `fatos_conversa`, `pos_venda_contatos` | `clientes`, `clientes_contatos`, `contatos`, `conversas`, `mensagens`, `processos`, `recebimentos`, `usuarios` | `bi.le_conversas` |
| `busca` | 6 | — | — | — |

| Módulo | Eventos |
|---|---|
| `tarefa` | `clicknm.mudou.v1`, `importacao.concluida.v1`, `tarefa.atribuida.v1`, `tarefa.atualizada.v1`, `tarefa.comentada.v1`, `tarefa.concluida.v1`, `tarefa.criada.v1`, `tarefa.desbloqueada.v1`, `tarefa.movida.v1`, `tarefa.status_mudou.v1`, `tempo.lancado.v1` |
| `agenda` | `agenda.conectada.v1`, `agendamento.link_gerado.v1`, `agendamento.marcado.v1`, `reuniao.desmarcada.v1`, `reuniao.marcada.v1` |
| `painel` | `painel.aberto.v1`, `painel.cartao_clicado.v1` |
| `bi` | `pos_venda.contato_registrado.v1` |
| `busca` | — |

| Tela (`web/src/features/`) | Chama em `/v1/` |
|---|---|
| `clicknm` | `clicknm`, `eu`, `publico`, `tarefas`, `usuarios` |
| `tarefas` | `clientes`, `processos`, `tarefas`, `usuarios` |
| `agenda` | `agenda`, `conversas` |
| `agendar` | `publico` |
| `painel` | `lembretes`, `painel`, `usuarios` |
| `bi` | `bi`, `clientes` |
| `busca-global` | `busca` |

## Escritório

Financeiro e recrutamento. Consultor: `consultor-escritorio`.

| Módulo | Arquivos Go | Tabelas que escreve | Só lê | Jobs |
|---|---|---|---|---|
| `financeiro` | 41 | `comprovantes`, `config_financeiro`, `honorarios`, `leituras_comprovante`, `metas_financeiras`, `parcelas_honorario`, `recebimentos`, `tarefas_meta` | `clientes`, `clientes_contatos`, `contatos`, `conversas`, `mensagens`, `midias`, `usuarios` | `ler-comprovantes` |
| `recrutamento` | 26 | `assinaturas_candidato`, `candidatos`, `convites_entrevista`, `entrevistas`, `links_candidato` | — | `recrutamento.analisar_assinatura`, `recrutamento.avaliar_entrevista`, `recrutamento.convidar_entrevista` |

| Módulo | Eventos |
|---|---|
| `financeiro` | `honorario.criado.v1`, `parcela.baixada.v1` |
| `recrutamento` | `candidato.assinatura_analisada.v1`, `candidato.cadastrado.v1`, `candidato.decidido.v1`, `entrevista.agendada.v1`, `entrevista.avaliada.v1` |

| Tela (`web/src/features/`) | Chama em `/v1/` |
|---|---|
| `financeiro` | `comprovantes`, `contatos`, `financeiro`, `honorarios`, `metas-financeiras`, `parcelas`, `tarefas-meta`, `usuarios` |
| `recebimentos` | `clientes`, `recebimentos`, `usuarios` |
| `entrevistas` | `candidatos`, `entrevistas`, `publico`, `templates` |

## Plataforma

Login, usuários, tenants, chaves, o barramento de eventos e as conexões. Consultor: `consultor-plataforma`.

| Módulo | Arquivos Go | Tabelas que escreve | Só lê | Jobs |
|---|---|---|---|---|
| `plataforma` | 52 | `chaves_plataforma`, `eventos` | — | `eventos.distribuir`, `eventos.entregar`, `eventos.limpar` |
| `usuario` | 18 | `convites`, `sessoes`, `tenants`, `usuarios` | — | — |
| `conexao` | 5 | — | — | — |

| Módulo | Eventos |
|---|---|
| `plataforma` | `chave.trocada.v1` |
| `usuario` | — |
| `conexao` | `conexao.trocada.v1` |

| Tela (`web/src/features/`) | Chama em `/v1/` |
|---|---|
| `login` | `eu`, `sessao` |
| `equipe` | `convites`, `tarefas`, `usuarios` |
| `chaves` | `plataforma` |

## Pontos de atenção medidos

- `conversas` é escrita por dois módulos: `conversa` e `contato`.
- `barema_semeado` e `tarefas_observacoes` existem nas migrations e nenhum `.sql` de módulo escreve nelas.
