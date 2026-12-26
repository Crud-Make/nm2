import { cn } from "cn";
import { useId, useState, type ReactNode } from "react";

import type { Pasta } from "../api/pasta";
import { useGravacao, type CampoDeTexto } from "./campo-que-grava";
import { Icone, type NomeDoIcone } from "./icones";

// uma linha de propriedade da pasta, como na tarefa da referência: ícone, rótulo cinza e o valor
// clicável que edita ali mesmo (spec 074, cenário 3)
export function Propriedade({
  icone,
  rotulo,
  children,
}: {
  icone: NomeDoIcone;
  rotulo: string;
  children: ReactNode;
}) {
  return (
    <div className="grid min-h-8 grid-cols-[6.75rem_minmax(0,1fr)] items-center gap-2 text-[13px]">
      <span className="flex items-center gap-2 truncate text-muted-foreground">
        <Icone nome={icone} classe="size-3.5 shrink-0" />
        {rotulo}
      </span>
      <div className="flex min-w-0 flex-wrap items-center gap-1">
        {children}
      </div>
    </div>
  );
}

export const Vazio = () => <span className="text-muted-foreground">Vazio</span>;

export const VALOR =
  "rounded-md px-1.5 py-1 text-left whitespace-nowrap hover:bg-pairar focus-visible:ring-2 focus-visible:ring-primary outline-none";

// texto que vira campo no clique e grava ao sair; Enter grava, Esc desiste
export function TextoNoLugar({
  pasta,
  campo,
  rotulo,
  tipo = "text",
  mostrar,
}: {
  pasta: Pasta;
  campo: CampoDeTexto;
  rotulo: string;
  tipo?: "text" | "date";
  mostrar?: (valor: string) => string;
}) {
  const { texto, setTexto, aviso, gravar, salvo } = useGravacao(pasta, campo);
  const [editando, setEditando] = useState(false);
  const id = useId();
  if (!editando) {
    return (
      <span className="flex flex-col">
        <button
          type="button"
          aria-label={`${rotulo}: ${salvo === "" ? "vazio" : salvo}. Editar`}
          className={VALOR}
          onClick={() => setEditando(true)}
        >
          {salvo === "" ? <Vazio /> : (mostrar?.(salvo) ?? salvo)}
        </button>
        {aviso !== undefined && <Aviso id={id} texto={aviso} />}
      </span>
    );
  }
  return (
    <span className="flex flex-col">
      <input
        aria-label={rotulo}
        autoFocus
        type={tipo}
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
        onBlur={() => (gravar(), setEditando(false))}
        onKeyDown={(e) => {
          if (e.key === "Enter") e.currentTarget.blur();
          if (e.key === "Escape") {
            setTexto(salvo);
            setEditando(false);
          }
        }}
        className={cn(
          "h-8 rounded-md border border-input bg-transparent px-2 text-sm",
        )}
      />
      {aviso !== undefined && <Aviso id={id} texto={aviso} />}
    </span>
  );
}

function Aviso({ id, texto }: { id: string; texto: string }) {
  return (
    <span id={`${id}-aviso`} role="alert" className="text-xs text-destructive">
      {texto}
    </span>
  );
}
