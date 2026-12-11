import { useRef } from "react";

import { Button } from "@/ui/button";

interface Props {
  rotulo: string;
  aceita: string;
  ocupado: boolean;
  aoEscolher: (arquivo: File) => void;
}

// botão que abre o seletor de arquivo do aparelho; limpa o campo para aceitar o mesmo arquivo de novo
export function EscolherArquivo({
  rotulo,
  aceita,
  ocupado,
  aoEscolher,
}: Props) {
  const campo = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={campo}
        type="file"
        accept={aceita}
        aria-label={rotulo}
        className="sr-only"
        tabIndex={-1}
        onChange={(evento) => {
          const arquivo = evento.target.files?.[0];
          evento.target.value = "";
          if (arquivo !== undefined) aoEscolher(arquivo);
        }}
      />
      <Button
        variante="contorno"
        disabled={ocupado}
        onClick={() => campo.current?.click()}
      >
        {ocupado ? "Enviando…" : rotulo}
      </Button>
    </>
  );
}
