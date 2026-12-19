import { cn } from "cn";
import { useState } from "react";

import type { PastaDaCarteira } from "../api/clientes";
import { useGrupos, useMoverCliente } from "../api/grupos";
import { Icone } from "./icones";

const ITEM =
  "flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-pairar";

// troca a pasta de clientes do cliente pelo menu da linha (spec 092, escopo 6)
export function MoverParaPasta({
  pasta,
  aoFechar,
}: {
  pasta: PastaDaCarteira;
  aoFechar: () => void;
}) {
  const [aberto, setAberto] = useState(false);
  const grupos = useGrupos();
  const mover = useMoverCliente();
  const ir = (grupoId: string | null) =>
    mover.mutate({ id: pasta.id, grupoId }, { onSuccess: aoFechar });
  return (
    <>
      <button
        type="button"
        aria-expanded={aberto}
        onClick={() => setAberto((a) => !a)}
        className={ITEM}
      >
        <Icone nome="pasta" classe="size-3.5" /> Mover para pasta
        <Icone nome="abaixo" classe="ml-auto size-3.5 text-muted-foreground" />
      </button>
      {aberto && (
        <span className="ml-3 block border-l pl-1">
          {grupos.isError && (
            <span className="block px-2 py-1 text-xs text-destructive">Pastas indisponíveis</span>
          )}
          {grupos.data?.length === 0 && (
            <span className="block px-2 py-1 text-xs text-muted-foreground">
              Nenhuma pasta criada
            </span>
          )}
          {grupos.data?.map((g) => (
            <button
              key={g.id}
              type="button"
              disabled={mover.isPending || g.id === pasta.grupoId}
              onClick={() => ir(g.id)}
              className={cn(ITEM, g.id === pasta.grupoId && "text-primary")}
            >
              <span className="truncate">{g.nome}</span>
              {g.id === pasta.grupoId && <Icone nome="ok" classe="ml-auto size-3.5" />}
            </button>
          ))}
          {pasta.grupoId !== undefined && (
            <button
              type="button"
              disabled={mover.isPending}
              onClick={() => ir(null)}
              className={cn(ITEM, "text-muted-foreground")}
            >
              Tirar da pasta
            </button>
          )}
          {mover.isError && (
            <span role="alert" className="block px-2 py-1 text-xs text-destructive">
              Não foi possível mover. Tente de novo.
            </span>
          )}
        </span>
      )}
    </>
  );
}
