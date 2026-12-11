import { useRef } from "react";

import { Button } from "@/ui/button";

interface Props {
  rotulo: string;
  aceita: string;
  ocupado: boolean;
  aoEscolher?: (arquivo: File) => void;
  // com este, o seletor aceita vários arquivos de uma vez
  aoEscolherVarios?: (arquivos: File[]) => void;
}

// botão que abre o seletor de arquivo do aparelho; limpa o campo para aceitar o mesmo arquivo de novo
export function EscolherArquivo({ rotulo, aceita, ocupado, aoEscolher, aoEscolherVarios }: Props) {
  const campo = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={campo}
        type="file"
        accept={aceita}
        multiple={aoEscolherVarios !== undefined}
        aria-label={rotulo}
        className="sr-only"
        tabIndex={-1}
        onChange={(evento) => {
          const arquivos = Array.from(evento.target.files ?? []);
          evento.target.value = "";
          if (aoEscolherVarios !== undefined && arquivos.length > 0) aoEscolherVarios(arquivos);
          else if (arquivos[0] !== undefined) aoEscolher?.(arquivos[0]);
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
