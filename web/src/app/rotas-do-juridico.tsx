import { createRoute, useNavigate } from "@tanstack/react-router";

import { validarBuscaDeProcessos } from "@/features/processos";
import { PaginaDoMinutoNM } from "@/features/minutonm";
import { EditorDaMinuta } from "@/features/minutonm/editor";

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

export const rotasDoJuridico = [processos, minutonm, editorDaMinuta] as const;
