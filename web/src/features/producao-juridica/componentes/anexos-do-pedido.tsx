import { useRef } from "react";

import { ACEITOS } from "../ia/ler-anexo";
import { Icone } from "./icones";
import { MAXIMO_DE_ANEXOS, type usePedidoAoCaco } from "./use-pedido-ao-caco";

type Anexos = ReturnType<typeof usePedidoAoCaco>["anexos"];

// até 5 anexos, na mesma linha das opções; o texto é lido no navegador e vai junto do pedido (spec 090, item 2)
export function AnexosDoPedido({ anexos }: { anexos: Anexos }) {
  const entrada = useRef<HTMLInputElement>(null);
  const cheio = anexos.lista.length >= MAXIMO_DE_ANEXOS;
  return (
    <>
      <button
        type="button"
        disabled={cheio || anexos.lendo}
        onClick={() => entrada.current?.click()}
        className="flex h-8 items-center gap-1.5 rounded-lg px-2 text-xs font-medium hover:bg-pairar disabled:opacity-60"
      >
        <Icone nome="documento" classe="size-4" />
        {anexos.lendo ? (
          "Lendo anexo…"
        ) : (
          <span>
            Anexar<span className="sr-only min-[1440px]:not-sr-only"> documentos (opcional)</span>
          </span>
        )}
      </button>
      <input
        ref={entrada}
        type="file"
        multiple
        accept={ACEITOS}
        aria-label="Escolher anexos"
        className="hidden"
        onChange={(e) => {
          void anexos.adicionar(Array.from(e.target.files ?? []));
          e.target.value = "";
        }}
      />
      {anexos.lista.map((a) => (
        <Chip key={a.nome} nome={a.nome} aoRemover={() => anexos.remover(a.nome)} />
      ))}
    </>
  );
}

function Chip({ nome, aoRemover }: { nome: string; aoRemover: () => void }) {
  return (
    <span className="pj-campo flex h-8 max-w-60 items-center gap-1.5 rounded-md pr-1 pl-2.5 text-xs">
      <Icone nome="clipe" classe="size-3.5 shrink-0" />
      <span className="truncate">{nome}</span>
      <button
        type="button"
        aria-label={`Remover ${nome}`}
        onClick={aoRemover}
        className="grid size-6 place-items-center rounded hover:bg-pairar"
      >
        <Icone nome="fechar" classe="size-3.5" />
      </button>
    </span>
  );
}
