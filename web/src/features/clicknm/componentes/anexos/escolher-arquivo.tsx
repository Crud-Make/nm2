import { useRef } from "react";

import { Button } from "@/ui/button";

interface Props {
  rotulo: string;
  rotuloDoCampo: string;
  enviando: boolean;
  desligado?: boolean;
  aoEscolher: (arquivo: File) => void;
}

// o campo de arquivo fica escondido; o botão com verbo abre a escolha
export function EscolherArquivo(p: Props) {
  const campo = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={campo}
        type="file"
        aria-label={p.rotuloDoCampo}
        className="hidden"
        onChange={(e) => {
          const f = e.target.files?.[0];
          if (f) p.aoEscolher(f);
          e.target.value = "";
        }}
      />
      <Button
        variante="contorno"
        className="h-8 px-3 text-xs"
        disabled={p.enviando || p.desligado === true}
        onClick={() => campo.current?.click()}
      >
        {p.enviando ? "Enviando arquivo…" : p.rotulo}
      </Button>
    </>
  );
}
