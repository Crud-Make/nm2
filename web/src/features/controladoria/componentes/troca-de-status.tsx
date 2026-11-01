import { cn } from "cn";
import { useState } from "react";

import type { Status } from "../estilos";
import { estiloDoStatus, LISTA_DE_STATUS, STATUS } from "../estilos";
import { useEditarPasta } from "../api/pasta";
import { Icone } from "./icones";

interface Props {
  id: string;
  nome: string;
  status: string;
  grande?: boolean;
}

// a bolinha diz onde a pasta está e um clique troca, na lista ou na pasta (cenário 17)
export function TrocaDeStatus({ id, nome, status, grande = false }: Props) {
  const [aberto, setAberto] = useState(false);
  const editar = useEditarPasta();
  const estilo = estiloDoStatus(status);
  const trocar = (novo: Status) => {
    setAberto(false);
    if (novo !== status) editar.mutate({ id, campos: { status: novo } });
  };
  return (
    <span className="relative shrink-0">
      <button
        type="button"
        title={estilo.rotulo}
        aria-label={`Status de ${nome}: ${estilo.rotulo}. Trocar status`}
        aria-expanded={aberto}
        disabled={editar.isPending}
        onClick={() => setAberto((a) => !a)}
        className={cn(
          "grid place-items-center rounded-full disabled:opacity-60",
          grande ? "size-10" : "size-7",
          estilo.disco,
        )}
      >
        <Icone nome={estilo.icone} classe={grande ? "size-5" : "size-3.5"} />
      </button>
      {editar.isError && (
        <span
          role="alert"
          className="absolute top-full left-0 mt-0.5 text-[11px] whitespace-nowrap text-destructive"
        >
          Status não salvou
        </span>
      )}
      {aberto && <MenuDeStatus atual={status} aoEscolher={trocar} />}
    </span>
  );
}

function MenuDeStatus({ atual, aoEscolher }: { atual: string; aoEscolher: (s: Status) => void }) {
  return (
    <span className="absolute left-0 z-20 mt-1 block w-56 rounded-lg border bg-card p-1 shadow-lg">
      {LISTA_DE_STATUS.map((s) => (
        <button
          key={s}
          type="button"
          onClick={() => aoEscolher(s)}
          className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-pairar"
        >
          <span className={cn("grid size-5 place-items-center rounded-full", STATUS[s].disco)}>
            <Icone nome={STATUS[s].icone} classe="size-3" />
          </span>
          <span className="flex-1">{STATUS[s].rotulo}</span>
          {s === atual && <Icone nome="ok" classe="size-3.5 text-primary" />}
        </button>
      ))}
    </span>
  );
}
