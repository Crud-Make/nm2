import { createRoute, useNavigate } from "@tanstack/react-router";

import { validarBuscaDeProcessos } from "@/features/processos";
import { PaginaDoMinutoNM } from "@/features/minutonm";
import { EditorDaMinuta } from "@/features/minutonm/editor";
import { TelaDaControladoria, TelaDaPasta } from "@/features/controladoria";
import { PaginaDaAudiencia, TelaDeAudiencias } from "@/features/audiencias";
import { TelaDeProducao, validarOrigemDaPeca } from "@/features/producao-juridica";
import { TelaDeCalculos } from "@/features/calculos";
import { TelaDeDocumentos } from "@/features/documentos";
import { TelaDeRecebimentos } from "@/features/recebimentos";
import { TelaDeTarefas, validarBuscaDeTarefas } from "@/features/tarefas";

import { LigacoesDoContato } from "./ligacoes-do-contato";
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
    return <PaginaDeProcessos busca={busca} aoNavegar={(search) => void navegar({ search })} />;
  },
});

// ?contato=<id> abre a aba do cliente; sem ele, a tela do escritório
const minutonm = createRoute({
  getParentRoute: () => autenticada,
  path: "/minutonm",
  validateSearch: (busca: Record<string, unknown>): { contato?: string } => ({
    contato: typeof busca.contato === "string" && busca.contato !== "" ? busca.contato : undefined,
  }),
  component: function RotaMinutoNM() {
    const { contato } = minutonm.useSearch();
    const { usuario } = minutonm.useRouteContext();
    return <PaginaDoMinutoNM contato={contato} admin={usuario.papel === "admin"} />;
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
        aoAbrir={(id) => void navegar({ to: "/controladoria/$id", params: { id } })}
      />
    );
  },
});

// a pasta do cliente (spec 031-B)
const pastaDoCliente = createRoute({
  getParentRoute: () => autenticada,
  path: "/controladoria/$id",
  component: function RotaPastaDoCliente() {
    const { id } = pastaDoCliente.useParams();
    const navegar = useNavigate();
    return (
      <TelaDaPasta
        key={id}
        id={id}
        ligacoes={LigacoesDoContato}
        aoVoltar={() => void navegar({ to: "/controladoria" })}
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
      <TelaDeAudiencias aoAbrir={(id) => void navegar({ to: "/audiencias/$id", params: { id } })} />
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
      <PaginaDaAudiencia key={id} id={id} aoVoltar={() => void navegar({ to: "/audiencias" })} />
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
    return <TelaDeProducao origem={origem} aoLimparOrigem={() => void navegar({ search: {} })} />;
  },
});

const calculos = createRoute({
  getParentRoute: () => autenticada,
  path: "/calculos",
  component: TelaDeCalculos,
});

// scanner e conversor com "Guardar na pasta" (spec 031-D, cenários 33 e 34)
const documentos = createRoute({
  getParentRoute: () => autenticada,
  path: "/documentos",
  component: function RotaDocumentos() {
    const navegar = useNavigate();
    return (
      <TelaDeDocumentos
        aoAbrirPasta={(id) => void navegar({ to: "/controladoria/$id", params: { id } })}
      />
    );
  },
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
  documentos,
  recebimentos,
  tarefas,
] as const;
