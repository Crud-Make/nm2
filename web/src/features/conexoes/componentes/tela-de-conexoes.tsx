import { Fragment, type ReactNode } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConexoes } from "../api/conexoes";
import { Button } from "@/ui/button";

import { type Conexao } from "../formatacao";
import { CanalDoClaude } from "./canal-do-claude";
import { Cartao, COLUNAS, COMPACTO } from "./cartao";
import { CartaoGoogle } from "./cartao-gmail";
import { WhatsappQr } from "./whatsapp-qr";

export type CartaoAberto =
  "outlook" | "google_agenda" | "gmail" | "drive" | "leads" | "avisar" | "automacoes" | "chaves";

interface Props {
  admin: boolean;
  aberto?: CartaoAberto;
  aoAbrir: (cartao: CartaoAberto | undefined) => void;
  // volta do Google: ?gmail=ok|erro, ?drive=ok|erro
  gmail?: "ok" | "erro";
  drive?: "ok" | "erro";
  // a rota monta as telas de outras features e a de Conexões só dá o lugar
  movimentacoes: ReactNode;
  agenda: ReactNode;
  // fontes de leads (feature captacao), montada pela rota
  leads: ReactNode;
  // destinos de webhook de saída (feature webhook-de-saida), só admin
  avisar: ReactNode;
  // regras de automação (feature automacoes), só admin
  automacoes: ReactNode;
  // chaves dos provedores de IA (feature chaves), só o dono da plataforma: ausente, a linha some
  chaves?: ReactNode;
  // histórico do ClickUp (feature historico, spec 094), só admin
  historico?: ReactNode;
}

export function TelaDeConexoes(props: Props) {
  const consulta = useConexoes();
  return (
    <main className="max-w-6xl space-y-3 px-4 py-3">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h1 className="text-xl font-semibold">Conexões</h1>
        {consulta.data !== undefined && <Resumo conexoes={consulta.data} />}
      </div>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as conexões">
          <Esqueleto className="h-48 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler as conexões."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <Tabela conexoes={consulta.data} {...props} />
      )}
    </main>
  );
}

function Tabela({ conexoes, ...p }: Props & { conexoes: Conexao[] }) {
  const {
    admin,
    aberto,
    aoAbrir,
    movimentacoes,
    agenda,
    leads,
    avisar,
    automacoes,
  } = p;
  return (
    <div className="divide-y border-y">
      <CabecalhoDaTabela />
      {conexoes.map((conexao) => (
        <Fragment key={conexao.tipo}>
        <Cartao
          conexao={conexao}
          admin={admin}
          aberto={aberto === conexao.tipo}
          aoAlternar={(abrir) =>
            aoAbrir(abrir ? (conexao.tipo as CartaoAberto) : undefined)
          }
          conteudo={conexao.tipo === "outlook" ? movimentacoes : agenda}
        />
        {conexao.tipo === "whatsapp" && admin && <WhatsappQr />}
        </Fragment>
      ))}
      <CartaoGoogle s="gmail" admin={admin} resultado={p.gmail} />
      <CartaoGoogle
        s="drive"
        admin={admin}
        resultado={p.drive}
        historico={p.historico}
      />
      {admin && <CanalDoClaude />}
      <LinhasProprias
        admin={admin}
        aberto={aberto}
        aoAbrir={aoAbrir}
        leads={leads}
        avisar={avisar}
        automacoes={automacoes}
        chaves={p.chaves}
      />
    </div>
  );
}

function CabecalhoDaTabela() {
  return (
    <div
      aria-hidden
      className={`${COLUNAS} hidden py-2 text-xs font-medium text-muted-foreground md:grid`}
    >
      <span>Conexão</span>
      <span>Conta</span>
      <span>Situação</span>
      <span>Última atividade</span>
      <span />
    </div>
  );
}

// o que importa de relance: quantas estão ligadas e o que caiu
function Resumo({ conexoes }: { conexoes: { situacao: string }[] }) {
  const ligadas = conexoes.filter((c) => c.situacao !== "nao_conectado").length;
  const problema = conexoes.filter(
    (c) => c.situacao === "caiu" || c.situacao === "vence_logo",
  ).length;
  return (
    <p className="text-sm text-muted-foreground tabular-nums">
      {ligadas} de {conexoes.length} conectadas
      {problema > 0 && (
        <span className="text-atencao">, {problema} precisa de atenção</span>
      )}
    </p>
  );
}

// entrada de leads e aviso a outro sistema não são conexões com terceiro: ficam em linha própria
function LinhaPropria(props: {
  titulo: string;
  descricao: string;
  rotulo: string;
  aberto: boolean;
  aoAlternar: (abrir: boolean) => void;
  conteudo: ReactNode;
}) {
  return (
    <section aria-label={props.titulo} className="py-2">
      <div className={COLUNAS}>
        <h2 className="text-[13px] font-semibold">{props.titulo}</h2>
        <p className="text-sm text-muted-foreground md:col-span-3">
          {props.descricao}
        </p>
        <div className="mt-2 md:mt-0 md:justify-self-end">
          <Button
            variante="contorno"
            className={COMPACTO}
            aria-expanded={props.aberto}
            onClick={() => props.aoAlternar(!props.aberto)}
          >
            {props.aberto ? "Fechar" : props.rotulo}
          </Button>
        </div>
      </div>
      {props.aberto && (
        <div className="mt-2 border-t pt-3">{props.conteudo}</div>
      )}
    </section>
  );
}

type PropsDasLinhas = Pick<
  Props,
  "admin" | "aberto" | "aoAbrir" | "leads" | "avisar" | "automacoes" | "chaves"
>;

function LinhasProprias({
  admin,
  aberto,
  aoAbrir,
  leads,
  avisar,
  automacoes,
  chaves,
}: PropsDasLinhas) {
  return (
    <>
      {chaves !== undefined && (
        <LinhaPropria
          titulo="Chaves de IA"
          descricao="As chaves da OpenAI que os agentes e o MinutoNM usam"
          rotulo="Ver chaves"
          aberto={aberto === "chaves"}
          aoAlternar={(abrir) => aoAbrir(abrir ? "chaves" : undefined)}
          conteudo={chaves}
        />
      )}
      <LinhaPropria
        titulo="Receber leads"
        descricao="Formulário do site e outros sistemas"
        rotulo="Ver fontes"
        aberto={aberto === "leads"}
        aoAlternar={(abrir) => aoAbrir(abrir ? "leads" : undefined)}
        conteudo={leads}
      />
      {admin && (
        <LinhaPropria
          titulo="Avisar outro sistema"
          descricao="Leva lead, mensagem e reunião para a planilha, o ERP ou o n8n"
          rotulo="Ver destinos"
          aberto={aberto === "avisar"}
          aoAlternar={(abrir) => aoAbrir(abrir ? "avisar" : undefined)}
          conteudo={avisar}
        />
      )}
      {admin && (
        <LinhaPropria
          titulo="Automações"
          descricao="Regras que cobram, etiquetam e avisam sozinhas"
          rotulo="Ver regras"
          aberto={aberto === "automacoes"}
          aoAlternar={(abrir) => aoAbrir(abrir ? "automacoes" : undefined)}
          conteudo={automacoes}
        />
      )}
    </>
  );
}
