import { useRef, type ReactNode } from "react";

import type { Canal } from "@/api/tipos";

import { tiposAceitos, type Escolha } from "../../regras/limites";
import { BotaoDaCaixa } from "./botao-da-caixa";
import { IconeClipe, IconeDocumento, IconeFoto } from "./icones";
import { usePopover } from "./use-popover";

interface Props {
  canal: Canal;
  aoEscolher: (arquivo: File) => void;
}

export function MenuDoClipe({ canal, aoEscolher }: Props) {
  const { aberto, area, alternar, fechar } = usePopover();
  const escolher = (arquivo: File) => {
    fechar();
    aoEscolher(arquivo);
  };
  return (
    <div ref={area} className="relative">
      <BotaoDaCaixa
        rotulo="Anexar"
        aria-expanded={aberto}
        aria-haspopup="menu"
        onClick={alternar}
      >
        <IconeClipe />
      </BotaoDaCaixa>
      {aberto && <OpcoesDoClipe canal={canal} aoEscolher={escolher} />}
    </div>
  );
}

// no Instagram a Meta só aceita PDF como documento (spec 005, cenário 5)
function OpcoesDoClipe({ canal, aoEscolher }: Props) {
  return (
    <div
      role="menu"
      aria-label="Anexar"
      className="absolute bottom-full left-0 z-20 mb-2 w-56 rounded-2xl border bg-card p-1.5 shadow-flutuante"
    >
      <Opcao
        canal={canal}
        escolha="documento"
        icone={<IconeDocumento />}
        rotulo={canal === "instagram" ? "Documento (só PDF)" : "Documento"}
        aoEscolher={aoEscolher}
      />
      <Opcao
        canal={canal}
        escolha="fotos-e-videos"
        icone={<IconeFoto />}
        rotulo="Fotos e vídeos"
        aoEscolher={aoEscolher}
      />
    </div>
  );
}

interface OpcaoProps extends Props {
  escolha: Escolha;
  icone: ReactNode;
  rotulo: string;
}

function Opcao({ canal, escolha, icone, rotulo, aoEscolher }: OpcaoProps) {
  const entrada = useRef<HTMLInputElement>(null);
  return (
    <>
      <button
        type="button"
        role="menuitem"
        onClick={() => entrada.current?.click()}
        className="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-sm hover:bg-pairar"
      >
        <span className="text-canal-acento-texto">{icone}</span>
        {rotulo}
      </button>
      <input
        ref={entrada}
        type="file"
        hidden
        aria-label={rotulo}
        accept={tiposAceitos(canal, escolha)}
        onChange={(evento) => {
          const arquivo = evento.target.files?.[0];
          evento.target.value = "";
          if (arquivo !== undefined) aoEscolher(arquivo);
        }}
      />
    </>
  );
}
