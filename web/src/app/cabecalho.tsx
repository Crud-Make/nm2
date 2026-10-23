import { useNavigate } from "@tanstack/react-router";

import type { Eu } from "@/api/tipos";
import { BotaoSair } from "@/features/login";

export function Cabecalho({ usuario }: { usuario: Eu }) {
  const navegar = useNavigate();
  return (
    <header className="flex h-12 shrink-0 items-center gap-3 border-b bg-card px-4 text-card-foreground">
      <span
        aria-hidden
        className="grid size-7 place-items-center rounded-md bg-muted text-xs font-semibold"
      >
        NM
      </span>
      <h1 className="text-sm font-medium">Caixa de entrada</h1>
      <span className="ml-auto hidden truncate text-sm opacity-80 sm:inline">
        {usuario.nome} · {usuario.escritorio.nome}
      </span>
      <div className="ml-auto sm:ml-0">
        <BotaoSair aoSair={() => void navegar({ to: "/login" })} />
      </div>
    </header>
  );
}
