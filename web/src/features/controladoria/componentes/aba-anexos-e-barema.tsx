import { cn } from "cn";
import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useBaremaDaPasta, type BaremaDaPasta } from "../api/barema";
import { BaremaDaPastaCartao } from "./barema-da-pasta";
import { ListaDeAnexos } from "./lista-de-anexos";

// aba "Anexos & Barema" do NM ONE (ClientePastaPage.tsx:380-445); "Escanear" já abre na pasta
export function AbaAnexosEBarema({
  pastaId,
  escanear,
}: {
  pastaId: string;
  // o scanner de features/documentos, montado pela rota com a pasta já escolhida
  escanear?: (aoFechar: () => void) => ReactNode;
}) {
  const barema = useBaremaDaPasta(pastaId);
  const [escaneando, setEscaneando] = useState(false);
  if (barema.isPending) {
    return (
      <Carregando rotulo="Carregando barema">
        <Esqueleto className="h-24" />
        <Esqueleto className="mt-4 h-48" />
      </Carregando>
    );
  }
  if (barema.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o barema da pasta. Confira a conexão e tente de novo."
        aoTentar={() => void barema.refetch()}
      />
    );
  }
  return (
    <div className="space-y-4">
      {escanear !== undefined && (
        <div className="flex justify-end">
          <Button variante="contorno" className="h-8" onClick={() => setEscaneando(true)}>
            Escanear documento
          </Button>
          {escaneando && escanear(() => setEscaneando(false))}
        </div>
      )}
      <Documentacao barema={barema.data} />
      <div className="grid gap-4 lg:grid-cols-2">
        <BaremaDaPastaCartao pastaId={pastaId} barema={barema.data} />
        <ListaDeAnexos pastaId={pastaId} />
      </div>
    </div>
  );
}

function Documentacao({ barema }: { barema: BaremaDaPasta }) {
  const percentual = barema.percentual ?? 0;
  const completo = barema.total > 0 && barema.recebidos === barema.total;
  const pendentes = barema.itens.filter((i) => i.status === "pendente").map((i) => i.rotulo);
  return (
    <section aria-label="Documentação" className="rounded-xl border bg-card p-4">
      <div className="mb-2 flex items-center justify-between gap-3">
        <span className="text-sm font-medium">Documentação</span>
        {barema.total > 0 && (
          <span
            className={cn(
              "text-sm font-bold tabular-nums",
              completo && "text-emerald-600 dark:text-emerald-400",
            )}
          >
            {percentual}% Completa
          </span>
        )}
      </div>
      <Barra percentual={percentual} completo={completo} />
      {barema.total === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">
          Nenhum barema atribuído a esta pasta ainda.
        </p>
      ) : completo ? (
        <p className="mt-3 text-sm font-medium text-emerald-600 dark:text-emerald-400">
          Documentação Básica Concluída — apta para iniciar a Produção Jurídica.
        </p>
      ) : (
        <p className="mt-3 text-xs text-muted-foreground">Faltam: {pendentes.join(", ")}</p>
      )}
    </section>
  );
}

function Barra({ percentual, completo }: { percentual: number; completo: boolean }) {
  return (
    <div
      role="progressbar"
      aria-valuenow={percentual}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-label="Documentos recebidos"
      className="h-2 overflow-hidden rounded-full bg-muted"
    >
      <div
        className={cn("h-full", completo ? "bg-emerald-500" : "bg-amber-400")}
        style={{ width: `${percentual}%` }}
      />
    </div>
  );
}
