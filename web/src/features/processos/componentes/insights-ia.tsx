import { cn } from "cn";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro } from "@/ui/estado";

import { ErroDaIa, useInsightsDoProcesso, type InsightsDoProcesso } from "../api/ia";

const NIVEL: Record<string, { rotulo: string; classe: string }> = {
  alta: { rotulo: "Alta", classe: "bg-destructive/10 text-destructive" },
  media: { rotulo: "Média", classe: "bg-amber-500/10 text-amber-700 dark:text-amber-400" },
  baixa: { rotulo: "Baixa", classe: "bg-muted text-muted-foreground" },
};

function Selo({ nivel }: { nivel: string }) {
  const n = NIVEL[nivel] ?? NIVEL.baixa!;
  return (
    <span className={cn("rounded px-1.5 py-0.5 text-xs font-medium", n.classe)}>{n.rotulo}</span>
  );
}

// spec 055, parte A: igual ao PainelInsights do NM ONE (ProcessoDetailPage.tsx:541); não roda ao abrir a ficha
export function InsightsIa({ processoId }: { processoId: string }) {
  const analise = useInsightsDoProcesso(processoId);
  const analisar = () => analise.mutate();
  return (
    <section aria-labelledby="titulo-insights" className="space-y-3">
      <h2 id="titulo-insights" className="text-sm font-semibold">
        Análise do processo
      </h2>
      {analise.isPending ? (
        <Carregando rotulo="Analisando o processo">
          <p className="text-sm">Analisando o processo…</p>
          <p className="text-xs text-muted-foreground">Lendo movimentações e prazos registrados</p>
        </Carregando>
      ) : analise.isError ? (
        <EstadoErro
          mensagem={
            analise.error instanceof ErroDaIa
              ? analise.error.message
              : "Não foi possível falar com a IA."
          }
          aoTentar={analisar}
        />
      ) : analise.data === undefined ? (
        <div className="rounded-md border px-3 py-3 text-sm">
          <p className="text-muted-foreground">
            A IA lê as movimentações registradas e diz o que a última exige, se há prazo aparente e
            se cabe pedido de celeridade. Você decide o que fazer com cada sugestão.
          </p>
          <Button className="mt-3 h-8" onClick={analisar}>
            Analisar agora
          </Button>
        </div>
      ) : (
        <Resultado r={analise.data} aoAtualizar={analisar} />
      )}
    </section>
  );
}

function Resultado({ r, aoAtualizar }: { r: InsightsDoProcesso; aoAtualizar: () => void }) {
  return (
    <div className="space-y-2 rounded-md border px-3 py-2.5 text-sm">
      <div className="flex items-center justify-between gap-3">
        <span className="text-xs text-muted-foreground">
          Análise gerada por IA, para revisão do advogado
        </span>
        <div className="flex items-center gap-2">
          <span className="text-xs">Atenção</span>
          <Selo nivel={r.nivelAtencao} />
          <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={aoAtualizar}>
            Atualizar
          </Button>
        </div>
      </div>
      <p>{r.situacao}</p>
      {r.oQueAUltimaMovimentacaoExige !== null && (
        <Campo titulo="O que a última movimentação exige">{r.oQueAUltimaMovimentacaoExige}</Campo>
      )}
      {r.prazoAparente !== null && <Campo titulo="Prazo mencionado">{r.prazoAparente}</Campo>}
      {r.cabeCeleridade && r.justificativaCeleridade !== null && (
        <Campo titulo="Pode caber pedido de celeridade">{r.justificativaCeleridade}</Campo>
      )}
      <Sugestoes itens={r.sugestoes} />
      {r.observacaoFinal !== null && (
        <p className="text-xs text-muted-foreground">{r.observacaoFinal}</p>
      )}
    </div>
  );
}

function Campo({ titulo, children }: { titulo: string; children: string }) {
  return (
    <div className="border-t pt-2">
      <p className="text-xs font-medium text-muted-foreground">{titulo}</p>
      <p className="mt-0.5">{children}</p>
    </div>
  );
}

function Sugestoes({ itens }: { itens: InsightsDoProcesso["sugestoes"] }) {
  if (itens.length === 0) return null;
  return (
    <div>
      <p className="text-xs font-medium text-muted-foreground">Sugestões — você decide</p>
      <ol className="mt-1 space-y-2">
        {itens.map((s, i) => (
          <li key={i} className="rounded border px-3 py-2">
            <div className="flex items-center gap-2">
              <span className="font-medium">{s.titulo}</span>
              <Selo nivel={s.urgencia} />
            </div>
            <p className="mt-0.5 text-xs text-muted-foreground">{s.detalhe}</p>
          </li>
        ))}
      </ol>
    </div>
  );
}
