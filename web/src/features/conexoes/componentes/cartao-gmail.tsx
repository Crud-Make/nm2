import type { ReactNode } from "react";

import { Button } from "@/ui/button";

import {
  useConectarGoogle,
  useDesconectarGoogle,
  useServicoGoogle,
  useSituacaoDrive,
  type ServicoGoogle,
} from "../api/gmail";
import { AcervoDoDrive, HistoricoSemDrive } from "./acervo-drive";
import { COLUNAS, COMPACTO } from "./cartao";

const NOMES: Record<ServicoGoogle, string> = {
  gmail: "Gmail",
  drive: "Google Drive",
};

// Gmail (spec 067) e Google Drive do escritório; resultado é a volta do Google (?gmail=ok|erro, ?drive=ok|erro)
export function CartaoGoogle(p: {
  s: ServicoGoogle;
  admin: boolean;
  resultado?: "ok" | "erro";
  // histórico do ClickUp (feature historico, spec 094), montado pela rota
  historico?: ReactNode;
}) {
  const nome = NOMES[p.s];
  const gmail = useServicoGoogle(p.s);
  const conectar = useConectarGoogle(p.s);
  const desconectar = useDesconectarGoogle(p.s);
  const d = gmail.data;
  const situacao =
    d === undefined
      ? gmail.isError
        ? "Não foi possível ler"
        : "Lendo…"
      : !d.configurada
        ? "Não configurado neste servidor"
        : !d.conectada
          ? "Não conectado"
          : d.erro !== undefined
            ? "Caiu: conecte de novo"
            : "Conectado";
  return (
    <section aria-label={nome} className="py-2">
      <div className={COLUNAS}>
        <h2 className="text-[13px] font-semibold">{nome}</h2>
        <p className="text-sm">{d?.endereco ?? "—"}</p>
        <p
          className={`text-sm ${d?.erro !== undefined ? "text-atencao" : "text-muted-foreground"}`}
        >
          {situacao}
        </p>
        <span />
        <div className="mt-2 flex gap-2 md:mt-0 md:justify-self-end">
          {p.admin && d?.configurada === true &&
            (!d.conectada || d.erro !== undefined) && (
              <Button
                className={COMPACTO}
                disabled={conectar.isPending}
                onClick={() => conectar.mutate()}
              >
                {d.conectada ? "Reconectar" : "Conectar com o Google"}
              </Button>
            )}
          {p.admin && d?.conectada === true && (
            <Button
              variante="contorno"
              className={COMPACTO}
              disabled={desconectar.isPending}
              onClick={() => desconectar.mutate()}
            >
              Desconectar
            </Button>
          )}
        </div>
      </div>
      {p.s === "drive" && d?.conectada === true && <SituacaoDrive />}
      {p.s === "drive" && p.admin && d?.conectada === true && <AcervoDoDrive historico={p.historico} />}
      {p.s === "drive" && p.admin && d?.conectada !== true && <HistoricoSemDrive historico={p.historico} />}
      {p.resultado === "ok" && (
        <p role="status" className="mt-2 text-sm">
          {nome} conectado.
        </p>
      )}
      {p.resultado === "erro" && (
        <p role="alert" className="mt-2 text-sm text-atencao">
          O Google não autorizou o {nome}. Tente de novo.
        </p>
      )}
      {desconectar.isError && (
        <p role="alert" className="mt-2 text-sm text-atencao">
          Não foi possível desconectar o {nome}.
        </p>
      )}
      {conectar.isError && (
        <p role="alert" className="mt-2 text-sm text-atencao">
          Não foi possível abrir o Google.
        </p>
      )}
    </section>
  );
}

function SituacaoDrive() {
  const q = useSituacaoDrive(true);
  const s = q.data;
  if (s === undefined)
    return (
      <p className={`mt-2 text-sm ${q.isError ? "text-atencao" : "text-muted-foreground"}`}>
        {q.isError ? "Não foi possível ler a sincronização." : "Lendo a sincronização…"}
      </p>
    );
  const quando =
    s.ultimoSincronizado === undefined
      ? "Nada sincronizado ainda: roda a cada 5 min, só nas pastas escolhidas"
      : `Último sincronizado em ${new Date(s.ultimoSincronizado).toLocaleString("pt-BR", { dateStyle: "short", timeStyle: "short" })}`;
  return (
    <div className="mt-2 text-sm" aria-live="polite">
      <p>
        {s.endereco ?? "Conta sem endereço"} · {s.arquivos.toLocaleString("pt-BR")} arquivos
        sincronizados · {s.indexadosNaBase.toLocaleString("pt-BR")} na base do Caco
      </p>
      <p className="text-muted-foreground">{quando}</p>
      {s.erro !== undefined && (
        <p role="alert" className="text-atencao">
          Erro na sincronização: {s.erro}
        </p>
      )}
    </div>
  );
}
