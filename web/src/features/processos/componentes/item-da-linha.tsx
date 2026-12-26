import { useState } from "react";

import { Button } from "@/ui/button";

import { dataBr, dataEHoraBr, diaEmSaoPaulo, rotuloDoTipo } from "../formatacao";
import type { Leitura, Movimentacao } from "../tipos";
import { CorrigirLeitura } from "./corrigir-leitura";
import { PrazoDaMovimentacao } from "./prazo";

export function ItemDaLinha({ movimentacao: m }: { movimentacao: Movimentacao }) {
  const [corrigindo, setCorrigindo] = useState(false);
  const data = m.dataMovimento ?? diaEmSaoPaulo(m.recebidoEm);
  return (
    <li className="space-y-1.5 py-3">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <p className="text-sm">
          <time dateTime={data} className="font-medium tabular-nums">
            {dataBr(data)}
          </time>
          {m.leitura?.tipo !== undefined && <> · {rotuloDoTipo(m.leitura.tipo)}</>}
        </p>
        <p className="text-xs text-muted-foreground">
          {m.origem === "email"
            ? `E-mail${m.remetente ? ` de ${m.remetente}` : ""}`
            : "Lançada pela equipe"}
        </p>
      </div>
      {corrigindo ? (
        <CorrigirLeitura movimentacao={m} aoFechar={() => setCorrigindo(false)} />
      ) : (
        <LeituraDaMovimentacao leitura={m.leitura} />
      )}
      <Texto movimentacao={m} />
      <div className="flex flex-wrap items-start justify-between gap-2">
        <PrazoDaMovimentacao movimentacaoId={m.id} prazo={m.prazo} />
        {!corrigindo && (
          <Button variante="fantasma" className="h-7 text-xs" onClick={() => setCorrigindo(true)}>
            Corrigir leitura
          </Button>
        )}
      </div>
    </li>
  );
}

function LeituraDaMovimentacao({ leitura }: { leitura?: Leitura }) {
  if (leitura === undefined) {
    return <p className="text-sm text-muted-foreground">Ainda não lida.</p>;
  }
  return (
    <div className="space-y-1 text-sm">
      {leitura.situacao === "a_conferir" && (
        <p>
          <span className="rounded-md bg-atencao-fundo px-2 py-0.5 text-xs font-medium text-atencao">
            a conferir
          </span>{" "}
          <span className="text-muted-foreground">
            Não deu para entender o texto; nada foi ao cliente.
          </span>
        </p>
      )}
      {leitura.resumoEquipe !== undefined && <p>{leitura.resumoEquipe}</p>}
      {leitura.resumoCliente !== undefined && (
        <p className="text-texto-2">
          <span className="text-muted-foreground">Ao cliente:</span> {leitura.resumoCliente}
        </p>
      )}
      <p className="text-xs text-muted-foreground">
        {leitura.avisadaEm === undefined
          ? "Não avisada ao cliente"
          : `Avisada ao cliente em ${dataEHoraBr(leitura.avisadaEm)}`}
        {leitura.editadaPelaEquipe && " · corrigida pela equipe"}
      </p>
    </div>
  );
}

function Texto({ movimentacao: m }: { movimentacao: Movimentacao }) {
  if (m.texto === undefined && m.assunto === undefined) return null;
  return (
    <details className="text-sm">
      <summary className="cursor-pointer text-muted-foreground">
        {m.assunto ?? "Texto da movimentação"}
      </summary>
      {m.texto !== undefined && <p className="mt-2 whitespace-pre-wrap">{m.texto}</p>}
    </details>
  );
}
