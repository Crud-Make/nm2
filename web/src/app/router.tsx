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
      throw redirect({ to: "/caixa", search: { aba: "precisa" } });
    }
  },
  component: function RotaLogin() {
    const navegar = useNavigate();
    return (
      <TelaDeLogin aoEntrar={() => void navegar({ to: "/caixa", search: { aba: "precisa" } })} />
    );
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
    throw redirect({ to: "/caixa", search: { aba: "precisa" } });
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
      void navegar({ search: (atual) => ({ ...atual, ...mudanca }) });
    const movimentacoes = {
      lista: (
        <ListaDeMovimentacoes
          semCliente={filtros.semCliente === 1}
          aberta={filtros.movimentacao}
          aoMudar={({ semCliente, aberta }) =>
            aoMudar({
              ...(semCliente === undefined ? {} : { semCliente: semCliente ? 1 : undefined }),
              ...(aberta === undefined ? {} : { movimentacao: aberta }),
            })
          }
        />
      ),
      detalhe: <DetalheDaMovimentacao id={filtros.movimentacao} />,
    };
    return (
      <CaixaDeEntrada
        filtros={filtros}
        euId={usuario.id}
        euNome={usuario.nome}
        aoMudar={aoMudar}
        movimentacoes={movimentacoes}
      />
    );
  },
});

// a volta do Google cai em /agenda?conexao=ok ou ?conexao=erro (contrato, retornoGoogle)
function validarConexao(busca: Record<string, unknown>): { conexao?: ResultadoDaConexao } {
  return busca.conexao === "ok" || busca.conexao === "erro" ? { conexao: busca.conexao } : {};
}

const agenda = createRoute({
  getParentRoute: () => autenticada,
  path: "/agenda",
  validateSearch: validarConexao,
  beforeLoad: ({ context }) => {
    if (context.usuario.papel !== "admin") {
      throw redirect({ to: "/caixa", search: { aba: "precisa" } });
    }
  },
  component: function RotaAgenda() {
    return <TelaDaAgenda conexao={agenda.useSearch().conexao} />;
  },
});

export function criarRouter(queryClient: QueryClient) {
  return createRouter({
    routeTree: raiz.addChildren([login, autenticada.addChildren([inicio, caixa, agenda])]),
    context: { queryClient },
    defaultErrorComponent: ErroDaRota,
  });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof criarRouter>;
  }
}
