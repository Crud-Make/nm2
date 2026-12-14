import type { PainelJuridico } from "../api/juridico";
import { diaCurto } from "../formatacao";
import { BarrasHorizontais, BarrasVerticais } from "./barras";
import { TempoMedioDeResposta } from "./extras";
import { VAZIO } from "./juridico-blocos";
import { Bloco } from "./pecas";

type Produtividade = PainelJuridico["produtividade"];

export function iniciais(nome: string): string {
  const partes = nome.trim().split(/\s+/).filter(Boolean);
  const primeira = partes[0]?.charAt(0) ?? "";
  const ultima = partes.length > 1 ? (partes[partes.length - 1]?.charAt(0) ?? "") : "";
  return (primeira + ultima).toUpperCase();
}

function Ranking({ ranking }: { ranking: NonNullable<Produtividade["ranking"]> }) {
  return (
    <Bloco
      icone="sobe"
      titulo="Ranking da equipe"
      subtitulo="Por tarefas concluídas, atualizado automaticamente"
    >
      {ranking.length === 0 ? (
        <p className={VAZIO}>Ainda não há tarefas suficientes para o ranking.</p>
      ) : (
        <ol className="space-y-3">
          {ranking.map((r, i) => (
            <li key={`${r.nome}-${i}`} className="flex items-center gap-3 text-sm">
              <span className="w-5 text-xs text-muted-foreground tabular-nums">{i + 1}º</span>
              <span
                aria-hidden
                className="grid size-8 shrink-0 place-items-center rounded-full bg-primary/10 text-xs font-medium text-primary"
              >
                {iniciais(r.nome)}
              </span>
              <span className="min-w-0 flex-1 truncate font-medium">{r.nome}</span>
              <span className="rounded bg-muted px-2 py-0.5 text-xs tabular-nums">
                {r.concluidas} concluídas
              </span>
            </li>
          ))}
        </ol>
      )}
    </Bloco>
  );
}

function ConcluidasPorDia({ dados, admin }: { dados: Produtividade; admin: boolean }) {
  return (
    <Bloco
      icone="funil"
      titulo="Tarefas concluídas por dia"
      subtitulo={`${admin ? "Todo o escritório" : "Suas tarefas"} — últimos registros`}
    >
      {dados.concluidasPorDia.length === 0 ? (
        <p className={`py-8 text-center ${VAZIO}`}>Ainda não há tarefas concluídas registradas.</p>
      ) : (
        <BarrasVerticais
          altura={200}
          barras={dados.concluidasPorDia.map((d) => ({
            rotulo: diaCurto(d.data),
            dica: `${diaCurto(d.data)}: ${d.total} concluídas`,
            partes: [{ valor: d.total, cor: "fill-primary" }],
          }))}
        />
      )}
    </Bloco>
  );
}

export function AbaProdutividade({ dados, admin }: { dados: Produtividade; admin: boolean }) {
  return (
    <div className="space-y-4">
      <div className="grid gap-4 lg:grid-cols-2">
        <ConcluidasPorDia dados={dados} admin={admin} />
        <Bloco
          icone="recibo"
          titulo="Petições produzidas"
          subtitulo="Documentos finalizados na Produção Jurídica, por colaborador"
        >
          {dados.peticoesPorPessoa.length === 0 ? (
            <p className={`py-8 text-center ${VAZIO}`}>Nenhuma petição finalizada ainda.</p>
          ) : (
            <BarrasHorizontais itens={dados.peticoesPorPessoa} cor="bg-primary" />
          )}
        </Bloco>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="rounded-xl border bg-card p-4">
          <p className="text-xs text-muted-foreground">Audiências realizadas</p>
          <p className="mt-1 text-2xl font-semibold tabular-nums">{dados.audienciasRealizadas}</p>
        </div>
        <TempoMedioDeResposta />
      </div>
      {dados.ranking !== undefined && <Ranking ranking={dados.ranking} />}
    </div>
  );
}
