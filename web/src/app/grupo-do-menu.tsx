import { Link } from "@tanstack/react-router";
import { cn } from "cn";

import type { GrupoDoMenu as Grupo, ItemDoMenu } from "./catalogo-do-menu";

export const CLASSE_DO_ITEM =
  "flex h-10 pressionar items-center gap-2.5 rounded-lg px-3 text-sm font-medium text-texto-2 hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

export const CLASSE_DO_ATIVO =
  "data-[status=active]:bg-canal-acento-suave data-[status=active]:font-semibold data-[status=active]:text-canal-acento-texto";

interface Props {
  grupo: Grupo;
  recolhido: boolean;
  fechado: boolean;
  aoAlternar: () => void;
  aoEscolher: () => void;
  primeiro: boolean;
}

// recolhido vale só no desktop (trilho): sem título, sempre aberto e com linha antes;
// na gaveta do celular o título aparece e o grupo fechado some
export function GrupoDoMenu({
  grupo,
  recolhido,
  fechado,
  aoAlternar,
  aoEscolher,
  primeiro,
}: Props) {
  const idDaLista = `menu-grupo-${grupo.id}`;
  return (
    <div className={cn(!primeiro && "mt-3", !primeiro && recolhido && "md:mt-1.5")}>
      {recolhido && !primeiro && (
        <hr className="mx-2 mb-1.5 h-px border-0 bg-border max-md:hidden" />
      )}
      <button
        type="button"
        aria-expanded={!fechado}
        aria-controls={idDaLista}
        onClick={aoAlternar}
        className={cn(
          "flex h-7 w-full items-center justify-between rounded-md px-3 text-[11px] font-semibold tracking-wide text-muted-foreground uppercase hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
          recolhido && "md:hidden",
        )}
      >
        {grupo.titulo}
        <SetaDoGrupo aberto={!fechado} />
      </button>
      <div
        id={idDaLista}
        hidden={fechado && !recolhido}
        className={cn("flex flex-col gap-0.5", fechado && "max-md:hidden")}
      >
        {grupo.itens.map((item) => (
          <ItemDoGrupo key={item.id} item={item} recolhido={recolhido} aoEscolher={aoEscolher} />
        ))}
      </div>
    </div>
  );
}

function ItemDoGrupo({
  item,
  recolhido,
  aoEscolher,
}: {
  item: ItemDoMenu;
  recolhido: boolean;
  aoEscolher: () => void;
}) {
  const { Icone } = item;
  return (
    <Link
      {...item.link}
      // a aba e os filtros da tela não tiram a marca do item
      activeOptions={{ includeSearch: false }}
      title={recolhido ? item.rotulo : undefined}
      onClick={aoEscolher}
      className={cn(CLASSE_DO_ITEM, CLASSE_DO_ATIVO, recolhido && "md:justify-center md:px-0")}
    >
      <Icone />
      <span className={cn("truncate", recolhido && "md:sr-only")}>{item.rotulo}</span>
    </Link>
  );
}

function SetaDoGrupo({ aberto }: { aberto: boolean }) {
  return (
    <svg
      viewBox="0 0 24 24"
      className={cn("size-3.5 shrink-0 transition-transform duration-150", !aberto && "-rotate-90")}
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      <path d="m6 9 6 6 6-6" />
    </svg>
  );
}
