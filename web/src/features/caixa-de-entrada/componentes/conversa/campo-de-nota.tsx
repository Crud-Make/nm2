import { useState } from "react";

import { Button } from "@/ui/button";

import { useCriarNota } from "../../api/notas";

const LIMITE = 4096;

// "Nota interna" junto da caixa de mensagem: abre o campo, salva e fecha
export function CampoDeNota({ conversaId }: { conversaId: string }) {
  const [aberto, setAberto] = useState(false);
  if (aberto)
    return (
      <FormularioDaNota
        conversaId={conversaId}
        aoFechar={() => setAberto(false)}
      />
    );
  return (
    <div className="flex shrink-0 justify-end border-t bg-muted px-3 py-1">
      <button
        type="button"
        onClick={() => setAberto(true)}
        className="rounded text-xs font-medium text-texto-2 underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        Nota interna
      </button>
    </div>
  );
}

function FormularioDaNota({
  conversaId,
  aoFechar,
}: {
  conversaId: string;
  aoFechar: () => void;
}) {
  const [texto, setTexto] = useState("");
  const criar = useCriarNota(conversaId);
  const sobra = LIMITE - [...texto].length;
  const invalida = texto.trim() === "" || sobra < 0;
  return (
    <form
      className="shrink-0 space-y-1.5 border-t bg-atencao-fundo px-3 py-2"
      onSubmit={(e) => {
        e.preventDefault();
        if (!invalida) criar.mutate(texto.trim(), { onSuccess: aoFechar });
      }}
    >
      <label
        htmlFor="texto-da-nota"
        className="text-xs font-medium text-atencao"
      >
        Nota interna: o cliente não vê
      </label>
      <textarea
        id="texto-da-nota"
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
        rows={3}
        autoFocus
        className="w-full resize-none rounded-md border bg-card px-2 py-1.5 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      />
      <AcoesDaNota
        sobra={sobra}
        erro={criar.isError}
        desativado={invalida || criar.isPending}
        aoCancelar={aoFechar}
      />
    </form>
  );
}

interface AcoesProps {
  sobra: number;
  erro: boolean;
  desativado: boolean;
  aoCancelar: () => void;
}

function AcoesDaNota({ sobra, erro, desativado, aoCancelar }: AcoesProps) {
  return (
    <div className="flex items-center justify-end gap-2">
      {erro && (
        <p role="alert" className="mr-auto text-xs text-destructive">
          Não foi possível salvar a nota. Tente de novo.
        </p>
      )}
      {sobra < 0 && (
        <span
          role="status"
          className="text-xs font-medium text-destructive tabular-nums"
        >
          {sobra}
        </span>
      )}
      <Button
        variante="fantasma"
        type="button"
        className="h-8"
        onClick={aoCancelar}
      >
        Cancelar
      </Button>
      <Button type="submit" className="h-8" disabled={desativado}>
        Salvar nota
      </Button>
    </div>
  );
}
