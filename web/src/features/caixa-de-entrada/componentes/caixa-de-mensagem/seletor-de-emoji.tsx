import { cn } from "cn";
import { useState } from "react";

import { BotaoDaCaixa } from "./botao-da-caixa";
import { categorias, type Categoria } from "./emojis";
import { IconeEmoji } from "./icones";
import { usePopover } from "./use-popover";

type AoEscolher = (emoji: string) => void;

// o seletor fica aberto entre um emoji e outro, como no WhatsApp; fecha com Esc ou clique fora
export function SeletorDeEmoji({ aoEscolher }: { aoEscolher: AoEscolher }) {
  const { aberto, area, alternar } = usePopover();
  return (
    <div ref={area} className="relative">
      <BotaoDaCaixa
        rotulo="Emoji"
        aria-expanded={aberto}
        aria-haspopup="dialog"
        onClick={alternar}
      >
        <IconeEmoji />
      </BotaoDaCaixa>
      {aberto && <PainelDeEmojis aoEscolher={aoEscolher} />}
    </div>
  );
}

function PainelDeEmojis({ aoEscolher }: { aoEscolher: AoEscolher }) {
  const [ativa, setAtiva] = useState(0);
  const categoria = categorias[ativa];
  return (
    <div
      role="dialog"
      aria-label="Escolher emoji"
      className="absolute bottom-full left-0 z-20 mb-2 flex h-80 w-[min(22rem,calc(100vw-2rem))] flex-col overflow-hidden rounded-2xl border bg-card shadow-flutuante"
    >
      <div
        role="tablist"
        aria-label="Categorias"
        className="flex shrink-0 border-b px-1"
      >
        {categorias.map((c, indice) => (
          <button
            key={c.nome}
            type="button"
            role="tab"
            aria-selected={indice === ativa}
            aria-label={c.nome}
            title={c.nome}
            onClick={() => setAtiva(indice)}
            className={cn(
              "flex-1 border-b-2 py-2 text-lg",
              indice === ativa
                ? "border-canal-acento"
                : "border-transparent opacity-60 hover:opacity-100",
            )}
          >
            {c.icone}
          </button>
        ))}
      </div>
      {categoria !== undefined && (
        <GradeDeEmojis categoria={categoria} aoEscolher={aoEscolher} />
      )}
    </div>
  );
}

function GradeDeEmojis({
  categoria,
  aoEscolher,
}: {
  categoria: Categoria;
  aoEscolher: AoEscolher;
}) {
  return (
    <div
      role="tabpanel"
      aria-label={categoria.nome}
      className="min-h-0 flex-1 overflow-y-auto p-2"
    >
      <p className="px-1 pb-1 text-xs font-medium text-muted-foreground">
        {categoria.nome}
      </p>
      <div className="grid grid-cols-8 gap-0.5">
        {categoria.emojis.map((emoji) => (
          <button
            key={emoji}
            type="button"
            aria-label={emoji}
            onClick={() => aoEscolher(emoji)}
            className="grid aspect-square place-items-center rounded-lg text-2xl hover:bg-pairar"
          >
            {emoji}
          </button>
        ))}
      </div>
    </div>
  );
}
