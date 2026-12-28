import { useState } from "react";

import { Button } from "@/ui/button";

import {
  ConfirmacaoEmDuvida,
  useConfirmarComprovante,
  useDescartarComprovante,
  useParcelasDoContato,
  type Comprovante,
  type Duvida,
} from "../api/comprovantes";
import { mensagemDoErro } from "../api/honorarios";
import { dataBr, dinheiro } from "../formatacao";
import { DuvidaDoComprovante } from "./duvida-do-comprovante";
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

type PropsAcoes = {
  confirmando: boolean;
  descartando: boolean;
  erro: Error | null;
  aoConfirmar: () => void;
  aoDescartar: () => void;
};

function Acoes({ confirmando, descartando, erro, aoConfirmar, aoDescartar }: PropsAcoes) {
  const ocupado = confirmando || descartando;
  return (
    <div className="flex flex-wrap items-center gap-1 lg:justify-end">
      <Button className="h-7 flex-1 text-xs lg:flex-none" disabled={ocupado} onClick={aoConfirmar}>
        {confirmando ? "Confirmando…" : "Confirmar"}
      </Button>
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs text-muted-foreground hover:text-destructive"
        disabled={ocupado}
        title="Não é um pagamento — descartar"
        onClick={aoDescartar}
      >
        {descartando ? "Descartando…" : "Descartar"}
      </Button>
      <Falha erro={erro} />
    </div>
  );
}

function useDecisao(c: Comprovante, aoDecidir: (a: string) => void) {
  // sem escolha da pessoa vale a sugestão de agora, que muda quando outra parcela é baixada
  const [escolhida, setEscolhida] = useState<string>();
  const escolha = escolhida ?? c.sugestao?.parcelaId ?? AVULSO;
  const confirmar = useConfirmarComprovante();
  const descartar = useDescartarComprovante();
  const duvida =
    confirmar.error instanceof ConfirmacaoEmDuvida ? confirmar.error.duvida : undefined;
  return {
    escolha,
    duvida,
    confirmando: confirmar.isPending,
    descartando: descartar.isPending,
    erro: duvida === undefined ? (confirmar.error ?? descartar.error) : descartar.error,
    mudar: (v: string) => {
      setEscolhida(v);
      confirmar.reset();
    },
    aoConfirmar: (ciente?: Duvida["duvidas"]) =>
      confirmar.mutate(
        {
          id: c.id,
          ...(escolha === AVULSO ? { avulso: true } : { parcelaId: escolha }),
          ...(ciente === undefined ? {} : { ciente }),
        },
        { onSuccess: (r) => aoDecidir(avisoDaConfirmacao(r.parcelaId)) },
      ),
    aoDescartar: () =>
      descartar.mutate(c.id, {
        onSuccess: () => aoDecidir("Descartado. Não entra no financeiro."),
      }),
  };
}

type PropsLinha = { c: Comprovante; aoDecidir: (a: string) => void };

export function LinhaDoComprovante({ c, aoDecidir }: PropsLinha) {
  const d = useDecisao(c, aoDecidir);
  const ocupado = d.confirmando || d.descartando;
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
      <Parcela c={c} escolha={d.escolha} mudar={d.mudar} ocupado={ocupado} />
      <Acoes
        confirmando={d.confirmando}
        descartando={d.descartando}
        erro={d.erro}
        aoConfirmar={() => d.aoConfirmar()}
        aoDescartar={d.aoDescartar}
      />
      <DuvidaDoComprovante
        repetido={c.repetido}
        duvida={d.duvida}
        avulso={d.escolha === AVULSO}
        ocupado={ocupado}
        aoConfirmar={() => d.aoConfirmar(d.duvida?.duvidas)}
      />
    </li>
  );
}
