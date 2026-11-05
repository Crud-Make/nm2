import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import { type Recebivel, useAbertasDoDia } from "../api/recebiveis";
import { dataBr, dinheiro } from "../formatacao";
import { CobrarPeloWhatsApp } from "./cobrar-pelo-whatsapp";

function Cliente({ p }: { p: Recebivel }) {
  const telefone = p.contato.telefone === undefined ? "" : ` · ${p.contato.telefone}`;
  const [cobrando, setCobrando] = useState(false);
  return (
    <li className="flex flex-col gap-2 px-3 py-2">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <span className="flex flex-col">
          <span className="font-medium">{p.contato.nome}</span>
          <span className="text-xs text-muted-foreground">
            {p.descricao} · parcela {p.numero}
            {telefone}
          </span>
        </span>
        <span className="flex items-baseline gap-2">
          <span className={p.vencida ? "text-destructive tabular-nums" : "tabular-nums"}>
            {dinheiro(p.valorCentavos)}
          </span>
          {!cobrando ? (
            <Button
              variante="contorno"
              className="h-7 px-2 text-xs"
              onClick={() => setCobrando(true)}
            >
              Cobrar pelo WhatsApp
            </Button>
          ) : null}
        </span>
      </div>
      {cobrando ? (
        <CobrarPeloWhatsApp
          parcelaId={p.id}
          nome={p.contato.nome}
          aoFechar={() => setCobrando(false)}
        />
      ) : null}
    </li>
  );
}

function Lista({ itens, total }: { itens: Recebivel[]; total: number }) {
  if (itens.length === 0) {
    return <p className="text-sm text-muted-foreground">Nenhuma cobrança em aberto neste dia.</p>;
  }
  return (
    <>
      <ul className="divide-y rounded-md border text-sm">
        {itens.map((p) => (
          <Cliente key={p.id} p={p} />
        ))}
      </ul>
      {total > itens.length ? (
        <p className="text-xs text-muted-foreground">
          Mostrando {itens.length} de {total}.
        </p>
      ) : null}
    </>
  );
}

function ListaCarregando() {
  return (
    <Carregando rotulo="Carregando os clientes do dia">
      <ul className="divide-y rounded-md border">
        {Array.from({ length: 3 }, (_, i) => (
          <li key={i} className="flex items-center justify-between gap-2 px-3 py-2">
            <span className="flex flex-1 flex-col gap-1.5">
              <Esqueleto className="h-3.5 w-2/5" />
              <Esqueleto className="h-3 w-3/5" />
            </span>
            <Esqueleto className="h-3.5 w-16" />
          </li>
        ))}
      </ul>
    </Carregando>
  );
}

export function ClientesDoDia({ dia }: { dia: string }) {
  const consulta = useAbertasDoDia(dia);
  return (
    <section aria-label={`Clientes de ${dataBr(dia)}`} className="flex flex-col gap-2">
      <h4 className="text-sm font-medium">Cobranças em aberto em {dataBr(dia)}</h4>
      {consulta.isPending ? (
        <ListaCarregando />
      ) : consulta.isError ? (
        <p role="alert" className="text-sm text-destructive">
          Não deu para carregar os clientes do dia.{" "}
          <button type="button" className="underline" onClick={() => void consulta.refetch()}>
            Tentar de novo
          </button>
        </p>
      ) : (
        <Lista itens={consulta.data.itens} total={consulta.data.total} />
      )}
    </section>
  );
}
