import { useState } from "react";

import { Button } from "@/ui/button";

import { useLigar } from "../api/processos";
import { comoFoiLigado } from "../formatacao";
import type { FichaProcesso } from "../tipos";
import { BuscaDeContato } from "./busca-de-contato";
import { ErroDoFormulario } from "./formulario";

// o processo ligado ao contato errado leva o andamento a outra pessoa: a ficha mostra a quem e como
export function ClienteDoProcesso({ ficha: f }: { ficha: FichaProcesso }) {
  const [trocando, setTrocando] = useState(false);
  const ligar = useLigar(f.id);
  const aoLigar = (contatoId: string) =>
    ligar.mutate(contatoId, { onSuccess: () => setTrocando(false) });
  return (
    <section aria-label="Cliente do processo" className="space-y-2 border-y py-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Atual ficha={f} />
        {!trocando && (
          <Button variante="contorno" className="h-8" onClick={() => setTrocando(true)}>
            {f.cliente === undefined ? "Ligar a um cliente" : "Trocar cliente"}
          </Button>
        )}
      </div>
      {trocando && (
        <Troca
          ocupado={ligar.isPending}
          aoEscolher={aoLigar}
          aoCancelar={() => setTrocando(false)}
        />
      )}
      <ErroDoFormulario
        erro={ligar.error}
        padrao="Não foi possível ligar o cliente. Tente de novo."
      />
    </section>
  );
}

function Atual({ ficha: f }: { ficha: FichaProcesso }) {
  if (f.cliente === undefined) {
    return (
      <p className="text-sm">
        Cliente:{" "}
        <span className="rounded-md bg-atencao-fundo px-2 py-0.5 text-xs font-medium text-atencao">
          sem cliente
        </span>
      </p>
    );
  }
  return (
    <div className="text-sm">
      <p>
        Cliente: <strong>{f.cliente.nome}</strong>
      </p>
      <p className="text-xs text-muted-foreground">{comoFoiLigado(f.ligadoPor)}</p>
    </div>
  );
}

function Troca(p: { ocupado: boolean; aoEscolher: (id: string) => void; aoCancelar: () => void }) {
  return (
    <div className="max-w-sm space-y-2">
      <BuscaDeContato
        id="ficha-cliente"
        ocupado={p.ocupado}
        aoEscolher={(c) => p.aoEscolher(c.id)}
      />
      <Button variante="fantasma" className="h-8" onClick={p.aoCancelar}>
        Cancelar
      </Button>
    </div>
  );
}
