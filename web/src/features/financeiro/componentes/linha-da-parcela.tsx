import { useState } from "react";

import { cn } from "cn";

import {
  useBaixarParcela,
  useReabrirParcela,
  mensagemDoErro,
  type Parcela,
} from "../api/honorarios";
import { dataBr, diaDoPagamento, dinheiro } from "../formatacao";
import { Icone } from "./icones";

const FALHA = "Não foi possível atualizar a parcela. Tente de novo.";

export function LinhaDaParcela({ parcela, bloqueada }: { parcela: Parcela; bloqueada: boolean }) {
  const baixar = useBaixarParcela();
  const reabrir = useReabrirParcela();
  const [erro, setErro] = useState<string>();
  const paga = parcela.situacao === "paga";
  const mutacao = paga ? reabrir : baixar;
  const agir = () => {
    setErro(undefined);
    mutacao.mutate(parcela.id, { onError: (falha) => setErro(mensagemDoErro(falha, FALHA)) });
  };
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <div className="flex h-8 min-w-0 items-center gap-3 rounded-md bg-muted/40 px-3">
        <span className="w-6 shrink-0 text-xs text-muted-foreground tabular-nums">
          {parcela.numero}
        </span>
        <Valor paga={paga} centavos={parcela.valorCentavos} />
        <Quando parcela={parcela} />
        {parcela.vencida && <Selo texto="vencida" />}
        <BotaoBaixa
          paga={paga}
          numero={parcela.numero}
          pendente={mutacao.isPending}
          desabilitado={bloqueada || parcela.situacao === "cancelada" || mutacao.isPending}
          aoClicar={agir}
        />
      </div>
      {erro !== undefined && (
        <p role="alert" className="text-xs text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}

function Valor({ paga, centavos }: { paga: boolean; centavos: number }) {
  return (
    <span
      className={cn(
        "shrink-0 text-[13px] font-medium tabular-nums",
        paga && "text-muted-foreground line-through",
      )}
    >
      {dinheiro(centavos)}
    </span>
  );
}

function Quando({ parcela }: { parcela: Parcela }) {
  const paga = parcela.situacao === "paga";
  const texto = paga
    ? `paga em ${parcela.pagoEm === undefined ? "—" : diaDoPagamento(parcela.pagoEm)}`
    : parcela.situacao === "cancelada"
      ? "cancelada"
      : `vence ${dataBr(parcela.vencimento)}`;
  return (
    <span
      className={cn(
        "min-w-0 truncate text-xs tabular-nums",
        parcela.vencida ? "font-medium text-destructive" : "text-muted-foreground",
      )}
    >
      {texto}
    </span>
  );
}

function Selo({ texto }: { texto: string }) {
  return (
    <span className="shrink-0 rounded-md border border-destructive/40 px-1.5 text-[10px] font-normal text-destructive">
      {texto}
    </span>
  );
}

function BotaoBaixa(p: {
  paga: boolean;
  numero: number;
  pendente: boolean;
  desabilitado: boolean;
  aoClicar: () => void;
}) {
  const rotulo = p.paga
    ? `Desfazer a baixa da parcela ${p.numero}`
    : `Marcar a parcela ${p.numero} como paga`;
  return (
    <button
      type="button"
      aria-label={rotulo}
      title={p.paga ? "Desfazer a baixa" : "Marcar como paga"}
      aria-busy={p.pendente}
      disabled={p.desabilitado}
      onClick={p.aoClicar}
      className={cn(
        "ml-auto grid size-7 shrink-0 place-items-center rounded-lg",
        p.paga
          ? "text-emerald-700 dark:text-emerald-400"
          : "text-muted-foreground hover:text-emerald-700",
      )}
    >
      <Icone nome={p.paga ? "desfazer" : "check"} className={p.paga ? "size-3.5" : "size-4"} />
    </button>
  );
}
