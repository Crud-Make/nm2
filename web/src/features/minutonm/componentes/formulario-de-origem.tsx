import type { ReactNode } from "react";

import { Button } from "@/ui/button";

interface Props {
  rotulo: string;
  aviso: string | null;
  enviando: boolean;
  podeEnviar: boolean;
  acao: { rotulo: string; enviando: string };
  aoEnviar: () => void;
  aoCancelar: () => void;
  children: ReactNode;
}

// casca comum de Colar texto e Adicionar link: campos, erro perto do botão, enviar e cancelar
export function FormularioDeOrigem(p: Props) {
  return (
    <form
      aria-label={p.rotulo}
      className="space-y-3 border-y py-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (p.podeEnviar && !p.enviando) p.aoEnviar();
      }}
    >
      {p.children}
      {p.aviso !== null && (
        <p role="alert" className="text-sm text-destructive">
          {p.aviso}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={!p.podeEnviar || p.enviando}>
          {p.enviando ? p.acao.enviando : p.acao.rotulo}
        </Button>
        <Button
          variante="fantasma"
          disabled={p.enviando}
          onClick={p.aoCancelar}
        >
          Cancelar
        </Button>
      </div>
    </form>
  );
}
