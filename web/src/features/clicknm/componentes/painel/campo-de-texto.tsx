import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

interface CampoProps {
  rotulo: string;
  acao: string;
  max: number;
  aoEnviar: (texto: string, fim: () => void) => void;
}

// texto curto com o botão ao lado; limpa só quando a escrita deu certo
export function CampoDeTexto({ rotulo, acao, max, aoEnviar }: CampoProps) {
  const [texto, setTexto] = useState("");
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const limpo = texto.trim();
    if (limpo !== "") aoEnviar(limpo, () => setTexto(""));
  };
  return (
    <form onSubmit={enviar} className="flex gap-2">
      <input
        aria-label={rotulo}
        value={texto}
        maxLength={max}
        onChange={(e) => setTexto(e.target.value)}
        className="h-8 min-w-0 flex-1 rounded-md border border-input bg-card px-2 text-[13px]"
      />
      <Button type="submit" variante="contorno" className="h-8">
        {acao}
      </Button>
    </form>
  );
}
