import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useConfirmarComprovante,
  useDescartarComprovante,
  useParcelasDoContato,
  type Comprovante,
} from "../api/comprovantes";
import { mensagemDoErro } from "../api/honorarios";
import { dataBr, dinheiro } from "../formatacao";
import { ImagemAmpliada } from "./imagem-ampliada";

// a mesma régua no cabeçalho e nas linhas; no celular cada comprovante vira um bloco empilhado
export const GRADE =
  "lg:grid lg:grid-cols-[minmax(0,1.6fr)_112px_120px_minmax(220px,1.3fr)_172px] lg:items-center lg:gap-4";

const AVULSO = "avulso";

type Escolha = { escolha: string; mudar: (v: string) => void; ocupado: boolean };

function valor(c: Comprovante) {
  return c.valorCentavos === undefined ? "ilegível" : dinheiro(c.valorCentavos);
}

function detalhe(c: Comprovante) {
  const pagador =
    c.pagador !== undefined && c.pagador !== c.contato.nome ? `pago por ${c.pagador}` : "";
  return [pagador, c.banco ?? ""].filter((t) => t !== "").join(" · ");
}

function rotulo(p: { numero: number; valorCentavos: number; vencimento: string }) {
  return `Parcela ${p.numero} · ${dinheiro(p.valorCentavos)} · vence ${dataBr(p.vencimento)}`;
}

function Motivo({ texto }: { texto: string | undefined }) {
  if (texto === undefined) return null;
  return (
    <span
      tabIndex={0}
      title={texto}
      aria-label={`Por que esta parcela: ${texto}`}
      className="grid size-7 shrink-0 cursor-help place-items-center rounded-lg text-xs text-muted-foreground hover:bg-pairar"
    >
      i
    </span>
  );
}

// a sugerida vem do servidor; as outras abertas do cliente só carregam quando a pessoa abre a escolha
function Parcela({ c, escolha, mudar, ocupado }: Escolha & { c: Comprovante }) {
  const [aberto, setAberto] = useState(false);
  const outras = useParcelasDoContato(c.contato.id, aberto);
  const s = c.sugestao;
  const lista = (outras.data ?? []).filter((p) => p.id !== s?.parcelaId);
  return (
    <div className="flex min-w-0 items-center gap-1">
      <select
        aria-label={`A qual parcela: ${c.contato.nome}`}
        value={escolha}
        disabled={ocupado}
        onFocus={() => setAberto(true)}
        onPointerDown={() => setAberto(true)}
        onChange={(e) => mudar(e.target.value)}
        className="h-7 min-w-0 flex-1 rounded-md border border-input bg-card px-2 text-xs"
      >
        {s !== undefined ? <option value={s.parcelaId}>{rotulo(s)}</option> : null}
        {lista.map((p) => (
          <option key={p.id} value={p.id}>
            {rotulo(p)}
          </option>
        ))}
        <option value={AVULSO}>Avulso (sem parcela)</option>
      </select>
      <Motivo texto={c.motivoSugestao} />
    </div>
  );
}

function Cliente({ c, data }: { c: Comprovante; data: string }) {
  const extra = detalhe(c);
  return (
    <div className="flex min-w-0 items-center gap-3">
      <ImagemAmpliada id={c.id} temImagem={c.temImagem} />
      <div className="min-w-0 flex-1">
        <p className="truncate text-[13px] font-medium">{c.contato.nome}</p>
        <p className="truncate text-[11px] text-muted-foreground">
          <span className="tabular-nums lg:hidden">
            {data}
            {extra !== "" ? " · " : ""}
          </span>
          {extra !== "" ? (
            extra
          ) : (
            <span className="hidden lg:inline">pagador não identificado</span>
          )}
        </p>
      </div>
      <p className="shrink-0 text-sm font-semibold tabular-nums lg:hidden">{valor(c)}</p>
    </div>
  );
}

function avisoDaConfirmacao(parcelaId: string | undefined) {
  return parcelaId !== undefined
    ? "Pagamento confirmado e parcela baixada."
    : "Pagamento confirmado como recebimento avulso.";
}

function Falha({ erro }: { erro: Error | null }) {
  if (erro === null) return null;
  return (
    <p role="alert" className="w-full text-xs text-destructive">
      {mensagemDoErro(erro, "Não foi possível concluir. Tente de novo.")}
    </p>
  );
}

type Mutacoes = {
  confirmar: ReturnType<typeof useConfirmarComprovante>;
  descartar: ReturnType<typeof useDescartarComprovante>;
};
type PropsAcoes = Mutacoes & { c: Comprovante; escolha: string; aoDecidir: (a: string) => void };

function Acoes({ c, escolha, aoDecidir, confirmar, descartar }: PropsAcoes) {
  const ocupado = confirmar.isPending || descartar.isPending;
  const aoConfirmar = () =>
    confirmar.mutate(
      { id: c.id, parcelaId: escolha === AVULSO ? undefined : escolha },
      { onSuccess: (r) => aoDecidir(avisoDaConfirmacao(r.parcelaId)) },
    );
  const aoDescartar = () =>
    descartar.mutate(c.id, { onSuccess: () => aoDecidir("Descartado. Não entra no financeiro.") });
  return (
    <div className="flex flex-wrap items-center gap-1 lg:justify-end">
      <Button className="h-7 flex-1 text-xs lg:flex-none" disabled={ocupado} onClick={aoConfirmar}>
        {confirmar.isPending ? "Confirmando…" : "Confirmar"}
      </Button>
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs text-muted-foreground hover:text-destructive"
        disabled={ocupado}
        title="Não é um pagamento — descartar"
        onClick={aoDescartar}
      >
        {descartar.isPending ? "Descartando…" : "Descartar"}
      </Button>
      <Falha erro={confirmar.error ?? descartar.error} />
    </div>
  );
}

export function LinhaDoComprovante({
  c,
  aoDecidir,
}: {
  c: Comprovante;
  aoDecidir: (a: string) => void;
}) {
  const [escolha, setEscolha] = useState(c.sugestao?.parcelaId ?? AVULSO);
  const confirmar = useConfirmarComprovante();
  const descartar = useDescartarComprovante();
  const ocupado = confirmar.isPending || descartar.isPending;
  const leitura = c.confianca === "alta" ? null : `leitura ${c.confianca}`;
  const data = c.pagoEm === undefined ? "—" : dataBr(c.pagoEm);
  return (
    <li className={`flex flex-col gap-2 px-3 py-1 hover:bg-pairar ${GRADE}`}>
      <Cliente c={c} data={data} />
      <div className="min-w-0">
        <p className="hidden text-xs tabular-nums lg:block">{data}</p>
        {leitura !== null ? <p className="text-[11px] text-atencao">{leitura}</p> : null}
      </div>
      <p className="hidden text-right text-sm font-semibold tabular-nums lg:block">{valor(c)}</p>
      <Parcela c={c} escolha={escolha} mudar={setEscolha} ocupado={ocupado} />
      <Acoes
        c={c}
        escolha={escolha}
        aoDecidir={aoDecidir}
        confirmar={confirmar}
        descartar={descartar}
      />
    </li>
  );
}
