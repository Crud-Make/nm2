import type { QueryClient } from "@tanstack/react-query";
import {
  createRootRouteWithContext,
  createRoute,
  createRouter,
  Outlet,
  redirect,
  useNavigate,
  useSearch,
  type ErrorComponentProps,
} from "@tanstack/react-router";

import {
  CaixaDeEntrada,
  useCanalDaTela,
  validarBusca,
  type FiltrosDaCaixa,
} from "@/features/caixa-de-entrada";
import { DetalheDaMovimentacao, ListaDeMovimentacoes } from "@/features/movimentacoes";
import { TelaDaAgenda, type ResultadoDaConexao } from "@/features/agenda";
import { TelaDeConexoes, type CartaoAberto } from "@/features/conexoes";
import { TelaDeFontes } from "@/features/captacao";
import { TelaDeDestinos } from "@/features/webhook-de-saida";
import { TelaDeAutomacoes } from "@/features/automacoes";
import { TelaDeTemplates } from "@/features/templates";
import { TelaDoAgente } from "@/features/agente";
import { CentralDeAvisos } from "@/features/avisos";
import { MinutasDoCliente, TelaDoMinutoNM } from "@/features/minutonm";
import { EditorDaMinuta } from "@/features/minutonm/editor";
import { opcoesSessao, TelaDeLogin } from "@/features/login";

import { Layout } from "./layout";

function ErroDaRota({ reset }: ErrorComponentProps) {
  return (
    <div role="alert" className="grid min-h-svh place-items-center p-6 text-center">
      <div className="space-y-2">
        <p>Algo deu errado nesta tela.</p>
        <button type="button" className="underline" onClick={reset}>
          Tentar de novo
        </button>
      </div>
    </div>
  );
}

const raiz = createRootRouteWithContext<{ queryClient: QueryClient }>()({ component: Outlet });

const login = createRoute({
  getParentRoute: () => raiz,
  path: "/login",
  beforeLoad: async ({ context }) => {
    if ((await context.queryClient.ensureQueryData(opcoesSessao)) !== null) {
      throw redirect({ to: "/caixa", search: { aba: "fila" } });
    }
  },
  component: function RotaLogin() {
    const navegar = useNavigate();
    return <TelaDeLogin aoEntrar={() => void navegar({ to: "/caixa", search: { aba: "fila" } })} />;
  },
});

const autenticada = createRoute({
  getParentRoute: () => raiz,
  id: "autenticada",
  beforeLoad: async ({ context }) => {
    const usuario = await context.queryClient.ensureQueryData(opcoesSessao);
    if (usuario === null) {
      throw redirect({ to: "/login" });
    }
    return { usuario };
  },
  component: function RotaAutenticada() {
    const { usuario } = autenticada.useRouteContext();
    const canal = useCanalDaTela(useSearch({ strict: false }));
    return (
      <Layout usuario={usuario} canal={canal}>
        <Outlet />
      </Layout>
    );
  },
});

const inicio = createRoute({
  getParentRoute: () => autenticada,
  path: "/",
  beforeLoad: () => {
    throw redirect({ to: "/caixa", search: { aba: "fila" } });
  },
});

const caixa = createRoute({
  getParentRoute: () => autenticada,
  path: "/caixa",
  validateSearch: validarBusca,
  component: function RotaCaixa() {
    const filtros = caixa.useSearch();
    const { usuario } = caixa.useRouteContext();
    const navegar = caixa.useNavigate();
    const aoMudar = (mudanca: Partial<FiltrosDaCaixa>) =>
      void navegar({ search: (atual) => ({ ...atual, ...mudanca, abaInvalida: undefined }) });
    return (
      <CaixaDeEntrada
        filtros={filtros}
        euId={usuario.id}
        euNome={usuario.nome}
        admin={usuario.papel === "admin"}
        aoMudar={aoMudar}
      />
    );
  },
});

// a volta do Google cai em /conexoes?conexao=ok ou ?conexao=erro (contrato, retornoGoogle)
interface BuscaDeConexoes {
  conexao?: ResultadoDaConexao;
  aberto?: CartaoAberto;
  semCliente?: 1;
  movimentacao?: string;
}

function validarConexoes(busca: Record<string, unknown>): BuscaDeConexoes {
  const { conexao, aberto, semCliente, movimentacao } = busca;
  return {
    conexao: conexao === "ok" || conexao === "erro" ? conexao : undefined,
    aberto:
      aberto === "outlook" ||
      aberto === "google_agenda" ||
      aberto === "leads" ||
      aberto === "avisar" ||
      aberto === "automacoes"
        ? aberto
        : undefined,
    semCliente: semCliente === 1 || semCliente === "1" ? 1 : undefined,
    movimentacao:
      typeof movimentacao === "string" && movimentacao !== "" ? movimentacao : undefined,
  };
}

const conexoes = createRoute({
  getParentRoute: () => autenticada,
  path: "/conexoes",
  validateSearch: validarConexoes,
  component: function RotaConexoes() {
    const busca = conexoes.useSearch();
    const { usuario } = conexoes.useRouteContext();
    const navegar = conexoes.useNavigate();
    const admin = usuario.papel === "admin";
    const mudar = (mudanca: Partial<BuscaDeConexoes>) =>
      void navegar({ search: (atual) => ({ ...atual, ...mudanca }) });
    const movimentacoes = (
      <div className="grid h-[32rem] overflow-hidden rounded-xl border md:grid-cols-[22rem_1fr]">
        <ListaDeMovimentacoes
          semCliente={busca.semCliente === 1}
          aberta={busca.movimentacao}
          aoMudar={({ semCliente, aberta }) =>
            mudar({
              ...(semCliente === undefined ? {} : { semCliente: semCliente ? 1 : undefined }),
              ...(aberta === undefined ? {} : { movimentacao: aberta }),
            })
          }
        />
        <DetalheDaMovimentacao id={busca.movimentacao} />
      </div>
    );
    return (
      <TelaDeConexoes
        admin={admin}
        aberto={busca.conexao === undefined ? busca.aberto : "google_agenda"}
        aoAbrir={(aberto) => mudar({ aberto })}
        movimentacoes={movimentacoes}
        agenda={<TelaDaAgenda conexao={busca.conexao} />}
        leads={<TelaDeFontes admin={admin} />}
        avisar={<TelaDeDestinos />}
        automacoes={<TelaDeAutomacoes />}
      />
    );
  },
});

const templates = createRoute({
  getParentRoute: () => autenticada,
  path: "/templates",
  component: function RotaTemplates() {
    const { usuario } = templates.useRouteContext();
    return <TelaDeTemplates admin={usuario.papel === "admin"} />;
  },
});

const agente = createRoute({
  getParentRoute: () => autenticada,
  path: "/agente",
  component: function RotaAgente() {
    const { usuario } = agente.useRouteContext();
    return <TelaDoAgente admin={usuario.papel === "admin"} />;
  },
});

const avisos = createRoute({
  getParentRoute: () => autenticada,
  path: "/avisos",
  component: function RotaAvisos() {
    const navegar = useNavigate();
    // o destino vem pronto do servidor (spec 013, critério 6); o front só navega
    return <CentralDeAvisos aoAbrir={(rota) => void navegar({ href: rota })} />;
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
    const navegar = useNavigate();
    // a rota do editor é do front-editor (/minutas/$minutaId)
    const aoAbrir = (minutaId: string) => void navegar({ href: `/minutas/${minutaId}` });
    return contato === undefined ? (
      <TelaDoMinutoNM admin={usuario.papel === "admin"} aoAbrir={aoAbrir} />
    ) : (
      <MinutasDoCliente contatoId={contato} aoAbrir={aoAbrir} />
    );
  },
});

const agenda = createRoute({
  getParentRoute: () => autenticada,
  path: "/agenda",
  validateSearch: validarConexoes,
  // a volta do Google pode ainda cair aqui: leva o resultado junto
  beforeLoad: ({ search }) => {
    throw redirect({ to: "/conexoes", search: { conexao: search.conexao } });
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

export function criarRouter(queryClient: QueryClient) {
  return createRouter({
    routeTree: raiz.addChildren([
      login,
      autenticada.addChildren([
        inicio,
        caixa,
        conexoes,
        templates,
        agente,
        avisos,
        minutonm,
        agenda,
        editorDaMinuta,
      ]),
    ]),
    context: { queryClient },
    defaultErrorComponent: ErroDaRota,
  });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof criarRouter>;
  }
}
