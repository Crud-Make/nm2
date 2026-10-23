import { useEffect, useLayoutEffect, useRef } from "react";

export interface Selecao {
  inicio: number;
  fim: number;
}

interface Props {
  texto: string;
  // muda depois de inserir um emoji: o campo volta o foco e põe o cursor logo após ele
  cursor: { posicao: number } | null;
  aoMudar: (texto: string) => void;
  aoSelecionar: (selecao: Selecao) => void;
  aoEnviar: () => void;
}

// cresce com o texto até ~6 linhas; Enter envia, Shift+Enter quebra linha (spec 005, cenário 2)
export function CampoDeTexto({ texto, cursor, aoMudar, aoSelecionar, aoEnviar }: Props) {
  const campo = useRef<HTMLTextAreaElement>(null);
  useLayoutEffect(() => {
    const elemento = campo.current;
    if (elemento === null) return;
    elemento.style.height = "auto";
    elemento.style.height = `${Math.min(elemento.scrollHeight, 144)}px`;
  });
  useEffect(() => {
    if (cursor === null) return;
    campo.current?.focus();
    campo.current?.setSelectionRange(cursor.posicao, cursor.posicao);
  }, [cursor]);

  return (
    <textarea
      ref={campo}
      rows={1}
      value={texto}
      aria-label="Mensagem"
      placeholder="Digite uma mensagem"
      onChange={(evento) => aoMudar(evento.target.value)}
      onSelect={(evento) =>
        aoSelecionar({
          inicio: evento.currentTarget.selectionStart,
          fim: evento.currentTarget.selectionEnd,
        })
      }
      onKeyDown={(evento) => {
        if (evento.key !== "Enter" || evento.shiftKey || evento.nativeEvent.isComposing) return;
        evento.preventDefault();
        aoEnviar();
      }}
      className="max-h-36 min-h-10 flex-1 resize-none rounded-lg bg-card px-3 py-2.5 text-[15px] leading-5 text-foreground outline-none placeholder:text-muted-foreground"
    />
  );
}
