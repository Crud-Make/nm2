import type { Relatorio } from "../api/semana";
import { diaMes, NOME_DO_FATO } from "../semana";
import { Indicador } from "./indicador";
import { Pendencia } from "./pendencia";

export function Movimento({ rel }: { rel: Relatorio }) {
  const m = rel.movimento;
  const f = rel.funil;
  return (
    <section className="space-y-4 rounded-lg border bg-card p-4">
      <div className="flex flex-wrap items-baseline gap-2">
        <h2 className="text-sm font-semibold">Movimento</h2>
        <span className="text-xs text-muted-foreground">
          {diaMes(rel.inicio)} a {diaMes(rel.fim)} · comparado com a semana anterior
        </span>
      </div>
      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Indicador rotulo="Contatos novos" valor={m.contatosNovos} antes={m.contatosNovosAntes} />
        <Indicador rotulo="Mensagens recebidas" valor={m.recebidas} antes={m.recebidasAntes} />
        <Indicador rotulo="Respostas do escritório" valor={m.enviadas} antes={m.enviadasAntes} />
        <Indicador rotulo="Conversas movimentadas" valor={m.conversasAtivas} bom="neutro" />
      </div>
      <div className="grid grid-cols-2 gap-3 pt-1 lg:grid-cols-4">
        <Indicador
          rotulo="Contratos fechados"
          valor={f ? (f.fecharam ?? 0) : null}
          antes={f?.fecharamAntes}
        />
        <Indicador
          rotulo="Em andamento no funil"
          valor={f ? (f.emAndamento ?? 0) : null}
          bom="neutro"
        />
        <Indicador
          rotulo="Parados na 1ª etapa"
          valor={f ? (f.paradosNoTopo ?? 0) : null}
          bom="descer"
        />
        <Indicador rotulo="Fatos anotados" valor={rel.fatosTotal} bom="neutro" />
      </div>
    </section>
  );
}

function Grade({ a, aoAbrir }: { a: Relatorio["atencao"]; aoAbrir: (id: string) => void }) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <Pendencia
        titulo="Ficaram sem resposta"
        explica="Escreveram e ninguém respondeu depois disso."
        contatos={a.semResposta}
        tom="text-destructive"
        aoAbrir={aoAbrir}
      />
      <Pendencia
        titulo="Perguntaram do processo"
        explica="Quiseram saber o andamento e seguem aguardando."
        contatos={a.duvidaAberta}
        tom="text-canal-acento-texto"
        aoAbrir={aoAbrir}
      />
      <Pendencia
        titulo="Prometeram pagar e a data passou"
        explica="Disseram que pagariam há mais de 7 dias."
        contatos={a.pagamentoAtrasado}
        tom="text-atencao"
        aoAbrir={aoAbrir}
      />
      <Pendencia
        titulo="Reclamaram"
        explica="Reclamação registrada nos últimos 30 dias."
        contatos={a.reclamaram}
        tom="text-destructive"
        aoAbrir={aoAbrir}
      />
    </div>
  );
}

export function PrecisaDeAlguem({
  rel,
  aoAbrir,
}: {
  rel: Relatorio;
  aoAbrir: (id: string) => void;
}) {
  const a = rel.atencao;
  const total = [a.semResposta, a.duvidaAberta, a.pagamentoAtrasado, a.reclamaram].reduce(
    (soma, l) => soma + (l?.length ?? 0),
    0,
  );
  return (
    <section className="space-y-3 rounded-lg border bg-card p-4">
      <div className="flex flex-wrap items-baseline gap-2">
        <h2 className="text-sm font-semibold">Precisa de alguém</h2>
        <span className="text-xs text-muted-foreground">
          {total === 0
            ? "nada pendente nesta semana"
            : `${total} pendências · clique no nome para abrir a conversa`}
        </span>
      </div>
      <Grade a={a} aoAbrir={aoAbrir} />
    </section>
  );
}

function ListaDeFatos({ fatos }: { fatos: Relatorio["fatos"] }) {
  if (fatos === null)
    return (
      <p className="rounded-md bg-muted p-3 text-xs text-muted-foreground">Ainda não disponível.</p>
    );
  if (fatos.length === 0) {
    return (
      <p className="rounded-md bg-muted p-3 text-xs text-muted-foreground">
        Nenhum fato anotado nesta semana. Ou as conversas foram só troca de recados, ou a leitura
        ainda não passou por elas.
      </p>
    );
  }
  return (
    <div className="grid grid-cols-[repeat(auto-fill,minmax(190px,1fr))] gap-2">
      {fatos.map((x) => (
        <div key={x.tipo} className="flex min-w-0 items-center gap-2 rounded-md bg-muted p-3">
          <span className="min-w-0 flex-1 truncate text-xs">
            {NOME_DO_FATO[x.tipo ?? ""] ?? x.tipo}
          </span>
          <span className="text-sm font-semibold tabular-nums">{x.total}</span>
        </div>
      ))}
    </div>
  );
}

export function Fatos({ rel, aoAbrirCaixa }: { rel: Relatorio; aoAbrirCaixa: () => void }) {
  return (
    <section className="space-y-3 rounded-lg border bg-card p-4">
      <div className="flex flex-wrap items-baseline gap-2">
        <h2 className="text-sm font-semibold">O que se leu nas conversas</h2>
        <span className="text-xs text-muted-foreground">nesta semana, direto do WhatsApp</span>
      </div>
      <ListaDeFatos fatos={rel.fatos} />
      <button
        type="button"
        onClick={aoAbrirCaixa}
        className="text-xs text-canal-acento-texto hover:underline"
      >
        Abrir a caixa de entrada
      </button>
    </section>
  );
}
