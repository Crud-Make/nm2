import type { QueryClient } from "@tanstack/react-query";
import {
  createRoute,
  createRouter,
  redirect,
  useNavigate,
} from "@tanstack/react-router";

import {
  CaixaDeEntrada,
  TemplateDaConversa,
  validarBusca,
  type FiltrosDaCaixa,
} from "@/features/caixa-de-entrada";
import { AssistenteDoEscritorio, TelaDoChat, validarBuscaDoChat } from "@/features/chat";
import {
  DetalheDaMovimentacao,
  ListaDeMovimentacoes,
} from "@/features/movimentacoes";
import { PaginaDaAgenda, TelaDaAgenda } from "@/features/agenda";
import { TelaDaEquipe } from "@/features/equipe";
import { TelaDoFinanceiro } from "@/features/financeiro";
import { TelaDeConexoes } from "@/features/conexoes";
import { TelaDoHistorico } from "@/features/historico";
import { TelaDeFontes } from "@/features/captacao";
import { TelaDeDestinos } from "@/features/webhook-de-saida";
import { TelaDeAutomacoes } from "@/features/automacoes";
import {
  TelaDoAgente,
  validarBuscaDoAgente,
  type BuscaDoAgente,
  IdentidadeDoEscritorio,
} from "@/features/agente";
import { TelaDoConhecimento } from "@/features/conhecimento";
import { TelaDeChaves } from "@/features/chaves";
import { CentralDeAvisos } from "@/features/avisos";
import { TelaDoFunil } from "@/features/funil";
import { ReunioesDeVenda } from "@/features/reuniao-de-venda";

import { ErroDaRota } from "./erro-da-rota";
import { decisaoDaProposta, faixaDaConversa } from "./juntar-propostas";
import { validarConexoes, type BuscaDeConexoes } from "./busca-de-conexoes";
import { agendar } from "./rota-agendar";
import { formularioPublico } from "./rota-formulario";
import { autenticada, convite, login, raiz } from "./rota-autenticada";
import { geradorUtm, track } from "./rota-captacao";
import { contatos } from "./rota-contatos";
import { rotasDoEmpresarial } from "./rotas-do-empresarial";
import { entrevistaPublica, rotasDeEntrevistas } from "./rotas-de-entrevistas";
import { LigacoesDoContato } from "./ligacoes-do-contato";
import { rotasDoJuridico } from "./rotas-do-juridico";
import { rotasDoClickNM } from "./rotas-do-clicknm";
import { automacoes } from "./rota-automacoes";
import { treinar } from "./rota-treinar";
import { rotasDeConfiguracao } from "./rotas-de-configuracao";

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
      void navegar({
        search: (atual) => ({ ...atual, ...mudanca, abaInvalida: undefined }),
      });
    return (
      <CaixaDeEntrada
        filtros={filtros}
        euId={usuario.id}
        euNome={usuario.nome}
        admin={usuario.papel === "admin"}
        aoMudar={aoMudar}
        faixa={faixaDaConversa}
      />
    );
  },
});

// a volta do Google cai em /conexoes?conexao=ok ou ?conexao=erro (contrato, retornoGoogle)

const chat = createRoute({
  getParentRoute: () => autenticada,
  path: "/chat",
  validateSearch: validarBuscaDoChat,
  component: function RotaChat() {
    const { usuario } = chat.useRouteContext();
    const { conversa } = chat.useSearch();
    // key: outra marcação com o chat já aberto troca a conversa aberta
    return <TelaDoChat key={conversa} euId={usuario.id} conversaInicial={conversa} />;
  },
});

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
              ...(semCliente === undefined
                ? {}
                : { semCliente: semCliente ? 1 : undefined }),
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
        gmail={busca.gmail}
        drive={busca.drive}
        movimentacoes={movimentacoes}
        agenda={<TelaDaAgenda conexao={busca.conexao} admin={admin} />}
        leads={<TelaDeFontes admin={admin} />}
        avisar={<TelaDeDestinos />}
        automacoes={<TelaDeAutomacoes />}
        chaves={usuario.donoPlataforma === true ? <TelaDeChaves embutida /> : undefined}
        historico={admin ? <TelaDoHistorico /> : undefined}
      />
    );
  },
});

const agente = createRoute({
  getParentRoute: () => autenticada,
  path: "/agente",
  validateSearch: validarBuscaDoAgente,
  component: function RotaAgente() {
    const { usuario } = agente.useRouteContext();
    const busca = agente.useSearch();
    const navegar = agente.useNavigate();
    const aoMudar = (mudanca: Partial<BuscaDoAgente>) =>
      void navegar({ search: (atual) => ({ ...atual, ...mudanca }) });
    const admin = usuario.papel === "admin";
    return (
      <TelaDoAgente
        admin={admin}
        busca={busca}
        aoMudar={aoMudar}
        // os materiais leem o acervo, que a API só abre a gestor e admin (x-papel: gestor)
        travar={
          usuario.papel === "atendente"
            ? () => <p className="text-sm text-muted-foreground">Materiais: disponível para gestores.</p>
            : undefined
        }
      />
    );
  },
});

const conhecimento = createRoute({
  getParentRoute: () => autenticada,
  path: "/conhecimento",
  component: function RotaConhecimento() {
    const { usuario } = conhecimento.useRouteContext();
    return (
      <TelaDoConhecimento
        admin={usuario.papel === "admin"}
        ensinar={
          <div className="h-[calc(100dvh-3.5rem-2rem)] overflow-hidden rounded-lg border">
            <AssistenteDoEscritorio />
          </div>
        }
        identidade={<IdentidadeDoEscritorio admin={usuario.papel === "admin"} />}
      />
    );
  },
});

const chaves = createRoute({
  getParentRoute: () => autenticada,
  path: "/chaves",
  // as chaves moraram em Conexões (Thiago, 13/12/2026: "o certo seria tudo lá em conexões")
  beforeLoad: () => {
    throw redirect({ to: "/conexoes", search: { aberto: "chaves" } });
  },
});

const avisos = createRoute({
  getParentRoute: () => autenticada,
  path: "/avisos",
  component: function RotaAvisos() {
    const navegar = useNavigate();
    // o destino vem pronto do servidor (spec 013, critério 6); o front só navega
    return (
      <CentralDeAvisos
        aoAbrir={(rota) => void navegar({ href: rota })}
        decisaoDaProposta={decisaoDaProposta}
      />
    );
  },
});

// o envio de template da caixa, entregue ao painel do contato (spec 036, item 27)
function TemplateDoFunil(p: { conversaId: string; aoFechar: () => void }) {
  const { usuario } = funil.useRouteContext();
  return <TemplateDaConversa {...p} autorNome={usuario.nome} />;
}

const funil = createRoute({
  getParentRoute: () => autenticada,
  path: "/funil-vendas",
  validateSearch: (busca: Record<string, unknown>): { contato?: string } => ({
    contato: typeof busca.contato === "string" && busca.contato !== "" ? busca.contato : undefined,
  }),
  component: function RotaDoFunil() {
    const navegar = useNavigate();
    const { contato } = funil.useSearch();
    return (
      <TelaDoFunil
        contatoAberto={contato}
        template={TemplateDoFunil}
        ligacoes={LigacoesDoContato}
        reunioes={ReunioesDeVenda}
        aoVerConversa={(conversaId) =>
          void navegar({
            to: "/caixa",
            search: { aba: "todas", conversa: conversaId },
          })
        }
      />
    );
  },
});

const equipe = createRoute({
  getParentRoute: () => autenticada,
  path: "/equipe",
  component: function RotaEquipe() {
    const { usuario } = equipe.useRouteContext();
    return <TelaDaEquipe admin={usuario.papel === "admin"} />;
  },
});

const financeiro = createRoute({
  getParentRoute: () => autenticada,
  path: "/financeiro",
  validateSearch: (b: Record<string, unknown>): { parcela?: string; busca?: string } => ({
    parcela: typeof b.parcela === "string" && b.parcela !== "" ? b.parcela : undefined,
    busca: typeof b.busca === "string" && b.busca !== "" ? b.busca.slice(0, 100) : undefined,
  }),
  component: function RotaFinanceiro() {
    const { usuario } = financeiro.useRouteContext();
    const { parcela, busca } = financeiro.useSearch();
    return (
      <TelaDoFinanceiro admin={usuario.papel === "admin"} euId={usuario.id} parcela={parcela} busca={busca} />
    );
  },
});

const agenda = createRoute({
  getParentRoute: () => autenticada,
  path: "/agenda",
  validateSearch: validarConexoes,
  // a volta do Google pode ainda cair aqui: leva o resultado junto
  beforeLoad: ({ search }) => {
    if (search.conexao !== undefined) {
      throw redirect({ to: "/conexoes", search: { conexao: search.conexao } });
    }
  },
  component: function RotaAgenda() {
    const { usuario } = agenda.useRouteContext();
    return (
      <PaginaDaAgenda admin={usuario.papel === "admin"} euId={usuario.id} />
    );
  },
});

export function criarRouter(queryClient: QueryClient) {
  return createRouter({
    routeTree: raiz.addChildren([
      login,
      convite,
      entrevistaPublica,
      agendar,
      formularioPublico,
      treinar,
      track,
      autenticada.addChildren([
        inicio,
        geradorUtm,
        caixa,
        contatos,
        funil,
        chat,
        conexoes,
        automacoes,
        ...rotasDeConfiguracao,
        agente,
        conhecimento,
        chaves,
        avisos,
        equipe,
        financeiro,
        agenda,
        ...rotasDoJuridico,
        ...rotasDoEmpresarial,
        ...rotasDeEntrevistas,
        ...rotasDoClickNM,
      ]),
    ]),
    context: { queryClient },
    defaultErrorComponent: ErroDaRota,
    // baixa a tela quando o mouse passa no link do menu, para o clique abrir na hora
    defaultPreload: "intent",
  });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof criarRouter>;
  }
}
