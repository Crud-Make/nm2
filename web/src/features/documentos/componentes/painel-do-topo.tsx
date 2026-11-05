import { useEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";

// Painel pequeno que abre do ícone do topo (NM ONE AcoesDeDocumentoNoTopo.tsx, Popover do Radix).
// Sem dependência nova: Esc e clique fora fecham, setas andam entre as opções, o foco volta ao ícone.

const BOTAO =
  "grid size-9 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

export function Tracos({ tracos, classe = "size-5" }: { tracos: string[]; classe?: string }) {
  return (
    <svg
      aria-hidden
      viewBox="0 0 24 24"
      className={classe}
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      {tracos.map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}

interface Props {
  rotulo: string;
  tracos: string[];
  largura: string;
  children: (fechar: () => void) => ReactNode;
}

function usePainel() {
  const [aberto, setAberto] = useState(false);
  const bloco = useRef<HTMLDivElement>(null);
  const gatilho = useRef<HTMLButtonElement>(null);
  const painel = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!aberto) return;
    painel.current?.querySelector<HTMLElement>("[role=menuitem]")?.focus();
    const aoFora = (evento: PointerEvent) => {
      if (evento.target instanceof Node && !bloco.current?.contains(evento.target))
        setAberto(false);
    };
    document.addEventListener("pointerdown", aoFora);
    return () => document.removeEventListener("pointerdown", aoFora);
  }, [aberto]);

  const aoTeclar = (evento: KeyboardEvent<HTMLDivElement>) => {
    if (evento.key === "Escape") {
      evento.preventDefault();
      setAberto(false);
      gatilho.current?.focus();
      return;
    }
    if (evento.key !== "ArrowDown" && evento.key !== "ArrowUp") return;
    evento.preventDefault();
    const itens = [...(painel.current?.querySelectorAll<HTMLElement>("[role=menuitem]") ?? [])];
    const atual = itens.findIndex((item) => item === document.activeElement);
    const passo = evento.key === "ArrowDown" ? 1 : -1;
    itens[(atual + passo + itens.length) % itens.length]?.focus();
  };
  return { aberto, setAberto, bloco, gatilho, painel, aoTeclar };
}

export function PainelDoTopo({ rotulo, tracos, largura, children }: Props) {
  const { aberto, setAberto, bloco, gatilho, painel, aoTeclar } = usePainel();
  return (
    <div ref={bloco} className="relative" onKeyDown={aberto ? aoTeclar : undefined}>
      <button
        ref={gatilho}
        type="button"
        aria-label={rotulo}
        title={rotulo}
        aria-haspopup="menu"
        aria-expanded={aberto}
        onClick={() => setAberto((atual) => !atual)}
        className={BOTAO}
      >
        <Tracos tracos={tracos} />
      </button>
      {aberto && (
        <div
          ref={painel}
          role="menu"
          aria-label={rotulo}
          className={`absolute top-full right-0 z-50 mt-2.5 max-w-[calc(100vw-1.5rem)] rounded-xl border bg-card p-1.5 text-foreground shadow-flutuante ${largura}`}
        >
          {children(() => setAberto(false))}
        </div>
      )}
    </div>
  );
}

export function Cabecalho(props: { tracos: string[]; titulo: string; subtitulo: ReactNode }) {
  return (
    <div className="flex items-center gap-3 px-2.5 pt-2 pb-3">
      <span className="grid size-9 shrink-0 place-items-center rounded-xl bg-primary/12 text-primary ring-1 ring-primary/25 ring-inset">
        <Tracos tracos={props.tracos} classe="size-[18px]" />
      </span>
      <div className="min-w-0">
        <p className="text-sm leading-tight font-semibold">{props.titulo}</p>
        <p className="mt-0.5 flex items-center gap-1 text-[11px] text-muted-foreground">
          {props.subtitulo}
        </p>
      </div>
    </div>
  );
}

const SETA = ["m9 18 6-6-6-6"];

export function Opcao(props: {
  icone: ReactNode;
  titulo: string;
  descricao?: string;
  fim?: ReactNode;
  aoEscolher: () => void;
}) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={props.aoEscolher}
      className="group flex w-full items-center gap-3 rounded-lg px-2.5 py-2 text-left transition-colors hover:bg-pairar focus-visible:bg-pairar focus-visible:outline-none"
    >
      {props.icone}
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm leading-tight font-medium">{props.titulo}</p>
        {props.descricao && (
          <p className="mt-0.5 text-[11px] text-muted-foreground">{props.descricao}</p>
        )}
      </div>
      {props.fim ?? (
        <Tracos
          tracos={SETA}
          classe="size-4 text-muted-foreground/60 transition-transform group-hover:translate-x-0.5 group-hover:text-foreground"
        />
      )}
    </button>
  );
}

export function IconeDaOpcao({ tracos }: { tracos: string[] }) {
  return (
    <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-muted text-foreground/80 transition-colors group-hover:bg-primary/12 group-hover:text-primary">
      <Tracos tracos={tracos} classe="size-4" />
    </span>
  );
}
