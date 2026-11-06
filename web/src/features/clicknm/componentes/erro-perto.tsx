import { ErroDaApi } from "@/api/erro";

// o erro fica perto do campo, não em toast (rules/telas.md)
export function ErroPerto({ texto }: { texto: string | undefined }) {
  if (texto === undefined) return null;
  return (
    <p role="alert" className="text-sm text-destructive">
      {texto}
    </p>
  );
}

export function mensagemDoErro(erro: Error | null) {
  if (erro === null) return undefined;
  if (erro instanceof ErroDaApi && erro.titulo !== undefined) return erro.titulo;
  return "Não foi possível gravar. Confira a conexão e tente de novo.";
}
