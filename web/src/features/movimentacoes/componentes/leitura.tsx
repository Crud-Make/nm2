import type { components } from "@/api/esquema";

import { dataBr, horario } from "../formatacao";

type Movimentacao = components["schemas"]["Movimentacao"];

const TIPOS: Record<
  NonNullable<NonNullable<Movimentacao["leitura"]>["tipo"]>,
  string
> = {
  decisao: "Decisão",
  despacho: "Despacho",
  sentenca: "Sentença",
  acordao: "Acórdão",
  audiencia_marcada: "Audiência marcada",
  intimacao: "Intimação",
  juntada: "Juntada",
  outro: "Outro",
};

// só mostra; corrigir a leitura e o prazo é na ficha do processo
export function LeituraEPrazo({
  leitura,
  prazo,
}: Pick<Movimentacao, "leitura" | "prazo">) {
  return (
    <section
      aria-label="Leitura da movimentação"
      className="space-y-1 border-y py-3 text-sm"
    >
      {leitura === undefined ? (
        <p className="text-muted-foreground">Ainda não lida.</p>
      ) : (
        <>
          <p>
            {leitura.tipo !== undefined && (
              <strong>{TIPOS[leitura.tipo]}</strong>
            )}
            {leitura.situacao === "a_conferir" && (
              <span className="ml-2 rounded-md bg-atencao-fundo px-2 py-0.5 text-xs font-medium text-atencao">
                a conferir
              </span>
            )}
          </p>
          {leitura.resumoEquipe !== undefined && <p>{leitura.resumoEquipe}</p>}
          <p className="text-xs text-muted-foreground">
            {leitura.avisadaEm === undefined
              ? "Não avisada ao cliente"
              : `Avisada ao cliente em ${horario(leitura.avisadaEm)}`}
          </p>
        </>
      )}
      {prazo !== undefined && (
        <p className="tabular-nums">
          Prazo: {prazo.dias} {prazo.corrido ? "dias corridos" : "dias úteis"} ·
          até {dataBr(prazo.dataLimite)}
          {prazo.cumpridoEm !== undefined && " · cumprido"}
        </p>
      )}
    </section>
  );
}
