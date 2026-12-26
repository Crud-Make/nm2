import { cn } from "cn";

import { AVATARES, AvatarIlustrado, type Desenho } from "@/ui/avatar-da-pessoa";

import { useTrocarAvatar, type IdDoAvatar } from "../api/gerais";

interface Props {
  atual?: IdDoAvatar;
  temFoto: boolean;
}

const ANEL =
  "ring-2 ring-[#001b7f] ring-offset-2 ring-offset-card [[data-tema=escuro]_&]:ring-[#349dff]";

function Check() {
  return (
    <span className="absolute -top-1 -right-1 grid size-4 place-items-center rounded-full bg-[#001b7f] ring-2 ring-card [[data-tema=escuro]_&]:bg-[#349dff]">
      <svg viewBox="0 0 12 12" className="size-2.5" aria-hidden>
        <path
          d="M2.5 6.2 L5 8.6 L9.5 3.6"
          fill="none"
          stroke="#ffffff"
          strokeWidth={1.8}
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
    </span>
  );
}

interface OpcaoProps {
  desenho: Desenho;
  marcado: boolean;
  ocupado: boolean;
  aoEscolher: () => void;
}

function Opcao({ desenho, marcado, ocupado, aoEscolher }: OpcaoProps) {
  return (
    <button
      type="button"
      aria-pressed={marcado}
      aria-label={`Avatar ${Number(desenho.id.slice(-2))}: ${desenho.descricao}`}
      title={desenho.descricao}
      disabled={ocupado}
      onClick={aoEscolher}
      className={cn(
        "relative rounded-full transition-transform duration-150 hover:-translate-y-0.5 focus-visible:ring-2 focus-visible:ring-[#0045d5] focus-visible:ring-offset-2 focus-visible:outline-none disabled:cursor-wait",
        marcado && ANEL,
      )}
    >
      <AvatarIlustrado desenho={desenho} tamanho={44} />
      {marcado && <Check />}
    </button>
  );
}

function SemAvatar({ marcado, ocupado, aoEscolher }: Omit<OpcaoProps, "desenho">) {
  return (
    <button
      type="button"
      aria-pressed={marcado}
      disabled={ocupado}
      onClick={aoEscolher}
      className="rounded-md px-1.5 py-0.5 text-xs text-muted-foreground hover:bg-pairar hover:text-foreground aria-pressed:font-medium aria-pressed:text-foreground"
    >
      Sem avatar
    </button>
  );
}

// spec 097, item 5: grade 6×2 dos avatares; grava na hora pelo PUT /v1/eu/avatar
export function EscolhaDeAvatar({ atual, temFoto }: Props) {
  const trocar = useTrocarAvatar();
  const marcado = trocar.isPending ? (trocar.variables ?? undefined) : atual;
  const escolher = (id: IdDoAvatar | null) => {
    if (id !== (atual ?? null)) trocar.mutate(id);
  };
  return (
    <div className="space-y-2">
      <div className="flex items-baseline justify-between gap-3">
        <p className="text-[13px] font-medium">Ou escolha um avatar</p>
        <SemAvatar
          marcado={marcado === undefined}
          ocupado={trocar.isPending}
          aoEscolher={() => escolher(null)}
        />
      </div>
      <div className="grid w-max grid-cols-6 gap-2">
        {AVATARES.map((d) => (
          <Opcao
            key={d.id}
            desenho={d}
            marcado={marcado === d.id}
            ocupado={trocar.isPending}
            aoEscolher={() => escolher(d.id)}
          />
        ))}
      </div>
      <Aviso temFoto={temFoto} erro={trocar.isError} />
    </div>
  );
}

function Aviso({ temFoto, erro }: { temFoto: boolean; erro: boolean }) {
  if (erro) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não deu para trocar o avatar. Tente de novo.
      </p>
    );
  }
  if (!temFoto) return null;
  return (
    <p className="text-xs text-muted-foreground">
      Sua foto aparece no lugar do avatar enquanto estiver salva.
    </p>
  );
}
