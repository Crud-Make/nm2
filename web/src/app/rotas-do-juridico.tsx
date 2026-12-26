import { createRoute, useNavigate } from "@tanstack/react-router";

import { validarBuscaDeProcessos } from "@/features/processos";
import { PaginaDoMinutoNM } from "@/features/minutonm";
import { EditorDaMinuta } from "@/features/minutonm/editor";
import { AssistenteDoEscritorio, ChatDaPasta } from "@/features/chat";
import {
  TelaDaControladoria,
  TelaDaPasta,
  useEventosDaPasta,
} from "@/features/controladoria";
import { EscanearNaPasta } from "@/features/documentos";
import { PaginaDaAudiencia, TelaDeAudiencias } from "@/features/audiencias";
import {
  TelaDeProducao,
  validarOrigemDaPeca,
} from "@/features/producao-juridica";
import { TelaDeCalculos } from "@/features/calculos";
import { TelaDeRecebimentos } from "@/features/recebimentos";
import { TelaDeTarefas, validarBuscaDeTarefas } from "@/features/tarefas";

import { LigacoesDoContato } from "./ligacoes-do-contato";
import { MinutasDoContato } from "./minutas-do-contato";
import { PaginaDeProcessos } from "./pagina-de-processos";
import { autenticada } from "./rota-autenticada";

// Rotas do Jurídico (menu "Jurídico"); cada tela migrada do NM ONE acrescenta a sua aqui.
const processos = createRoute({
  getParentRoute: () => autenticada,
  path: "/processos",
  validateSearch: validarBuscaDeProcessos,
  component: function RotaProcessos() {
    const navegar = processos.useNavigate();
    const busca = processos.useSearch();
    return (
      <PaginaDeProcessos
        busca={busca}
        aoNavegar={(search) => void navegar({ search })}
      />
    );
  },
});

const textoDaBusca = (valor: unknown) =>
  typeof valor === "string" && valor !== "" ? valor : undefined;

// ?contato=<id> abre a aba do cliente; sem ele, a tela do escritório.
// ?origem=<id> abre o pedido com a conversa ou análise de onde a minuta sai (spec 056, item 6)
const minutonm = createRoute({
  getParentRoute: () => autenticada,
  path: "/minutonm",
  validateSearch: (
    busca: Record<string, unknown>,
  ): { contato?: string; origem?: string } => ({
    contato: textoDaBusca(busca.contato),
    origem: textoDaBusca(busca.origem),
  }),
  component: function RotaMinutoNM() {
    const { contato, origem } = minutonm.useSearch();
    const { usuario } = minutonm.useRouteContext();
    const { papel } = usuario;
    return (
      <PaginaDoMinutoNM
        contato={contato}
        origem={origem}
        admin={papel === "admin"}
        gestor={papel !== "atendente"}
      />
    );
  },
});

const editorDaMinuta = createRoute({
  getParentRoute: () => autenticada,
  path: "/minutas/$minutaId",
  component: function RotaEditorDaMinuta() {
    const { minutaId } = editorDaMinuta.useParams();
    return <EditorDaMinuta minutaId={minutaId} />;
  },
});

const controladoria = createRoute({
  getParentRoute: () => autenticada,
  path: "/controladoria",
  component: function RotaControladoria() {
    const { usuario } = controladoria.useRouteContext();
    const navegar = useNavigate();
    return (
      <TelaDaControladoria
        admin={usuario.papel === "admin"}
        usuarioId={usuario.id}
        caco={<AssistenteDoEscritorio />}
        aoAbrir={(id) =>
          void navegar({ to: "/controladoria/$id", params: { id } })
        }
      />
    );
  },
});

// a pasta do cliente (spec 031-B e 071-B): a conversa da equipe e o scanner vêm de outras features
const pastaDoCliente = createRoute({
  getParentRoute: () => autenticada,
  path: "/controladoria/$id",
  // ?aba=barema|pendencias|... abre a pasta direto na aba (spec 096)
  validateSearch: (b: Record<string, unknown>): { aba?: string } => ({
    aba: typeof b.aba === "string" && b.aba !== "" ? b.aba : undefined,
  }),
  component: function RotaPastaDoCliente() {
    const { id } = pastaDoCliente.useParams();
    const { aba } = pastaDoCliente.useSearch();
    const { usuario } = pastaDoCliente.useRouteContext();
    const navegar = useNavigate();
    // as mudanças da pasta intercaladas na conversa (spec 074, cenário 8)
    const eventos = useEventosDaPasta(id, usuario.id);
    return (
      <TelaDaPasta
        key={id}
        id={id}
        aba={aba}
        ligacoes={LigacoesDoContato}
        minutas={MinutasDoContato}
        escanear={EscanearNaPasta}
        admin={usuario.papel === "admin"}
        gestor={usuario.papel !== "atendente"}
        caco={(clienteId) => <AssistenteDoEscritorio clienteId={clienteId} />}
        conversa={
          <ChatDaPasta clienteId={id} euId={usuario.id} eventos={eventos} />
        }
        aoVoltar={() => void navegar({ to: "/controladoria" })}
        aoAbrirProcesso={(aberto) =>
          void navegar({ to: "/processos", search: { aberto } })
        }
        aoAbrirAudiencia={(a) =>
          void navegar({ to: "/audiencias/$id", params: { id: a } })
        }
        aoAbrirConversa={(conversa) =>
          void navegar({ to: "/caixa", search: { aba: "todas", conversa } })
        }
      />
    );
  },
});

// /audiencias e /audiencias/$id (spec 033)
const audiencias = createRoute({
  getParentRoute: () => autenticada,
  path: "/audiencias",
  component: function RotaAudiencias() {
    const navegar = useNavigate();
    return (
      <TelaDeAudiencias
        aoAbrir={(id) =>
          void navegar({ to: "/audiencias/$id", params: { id } })
        }
      />
    );
  },
});

const audiencia = createRoute({
  getParentRoute: () => autenticada,
  path: "/audiencias/$id",
  component: function RotaAudiencia() {
    const { id } = audiencia.useParams();
    const navegar = useNavigate();
    return (
      <PaginaDaAudiencia
        key={id}
        id={id}
        aoVoltar={() => void navegar({ to: "/audiencias" })}
      />
    );
  },
});

const producao = createRoute({
  getParentRoute: () => autenticada,
  path: "/producao-juridica",
  // ?movimentacao&processo&cliente&assunto&numero: peça a partir de uma movimentação (034-D)
  validateSearch: validarOrigemDaPeca,
  component: function RotaProducao() {
    const origem = producao.useSearch();
    const navegar = producao.useNavigate();
    return (
      <TelaDeProducao
        origem={origem}
        aoLimparOrigem={() => void navegar({ search: {} })}
      />
    );
  },
});

const calculos = createRoute({
  getParentRoute: () => autenticada,
  path: "/calculos",
  component: TelaDeCalculos,
});

// fora do menu, como no NM ONE (spec 038, critério 36)
const recebimentos = createRoute({
  getParentRoute: () => autenticada,
  path: "/recebimentos",
  component: TelaDeRecebimentos,
});

// ?aberto=<id> abre a tarefa; os avisos da Central usam /tarefas?aberto=<id>
const tarefas = createRoute({
  getParentRoute: () => autenticada,
  path: "/tarefas",
  validateSearch: validarBuscaDeTarefas,
  component: function RotaTarefas() {
    const { aberto } = tarefas.useSearch();
    const { usuario } = tarefas.useRouteContext();
    return <TelaDeTarefas aberto={aberto} euId={usuario.id} />;
  },
});

export const rotasDoJuridico = [
  processos,
  minutonm,
  editorDaMinuta,
  controladoria,
  pastaDoCliente,
  audiencias,
  audiencia,
  producao,
  calculos,
  recebimentos,
  tarefas,
] as const;
