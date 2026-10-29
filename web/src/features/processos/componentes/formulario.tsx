import { Button } from "@/ui/button";

import { mensagemDoErro } from "../formatacao";

// o erro fica perto do formulário que falhou, nunca num toast
export function ErroDoFormulario({ erro, padrao }: { erro: Error | null; padrao: string }) {
  if (erro === null) return null;
  return (
    <p role="alert" className="w-full text-sm text-destructive">
      {mensagemDoErro(erro, padrao)}
    </p>
  );
}

interface AcoesProps {
  rotulo: string;
  salvando: boolean;
  rotuloSalvando?: string;
  desabilitado?: boolean;
  aoCancelar: () => void;
  className?: string;
}

export function AcoesDoFormulario(p: AcoesProps) {
  return (
    <div className="flex gap-2">
      <Button
        type="submit"
        className={p.className}
        disabled={p.desabilitado === true || p.salvando}
      >
        {p.salvando ? (p.rotuloSalvando ?? "Salvando…") : p.rotulo}
      </Button>
      <Button variante="fantasma" className={p.className} onClick={p.aoCancelar}>
        Cancelar
      </Button>
    </div>
  );
}
