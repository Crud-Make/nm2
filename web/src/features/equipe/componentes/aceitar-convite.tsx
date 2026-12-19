import { useState, type FormEvent } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useAceitarConvite, type Eu } from "../api/convites";

const SEM_VALOR = "Este convite não vale mais. Peça outro ao administrador.";

// 410 (vencido, usado ou desconhecido), 409 e 422 trazem a frase no title (spec 040, item 9)
function mensagemDoErro(e: Error) {
  if (
    e instanceof ErroDaApi &&
    e.titulo !== undefined &&
    [409, 410, 422, 429].includes(e.status)
  ) {
    return e.titulo;
  }
  return "Não foi possível criar a conta. Confira a conexão e tente de novo.";
}

function problemaDaSenha(
  senha: string,
  confirmacao: FormDataEntryValue | null,
) {
  if (senha.length < 8) return "A senha precisa de pelo menos 8 caracteres";
  if (senha !== confirmacao) return "As senhas não conferem";
  return undefined;
}

export function AceitarConvite({
  token,
  aoEntrar,
}: {
  token: string;
  aoEntrar: (eu: Eu) => void;
}) {
  const aceitar = useAceitarConvite();
  const [erro, setErro] = useState<string>();
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const dados = new FormData(evento.currentTarget);
    const senha = String(dados.get("senha") ?? "");
    const invalida = problemaDaSenha(senha, dados.get("confirmacao"));
    setErro(invalida);
    if (invalida !== undefined) return;
    aceitar.mutate(
      { token, senha },
      { onSuccess: aoEntrar, onError: (e) => setErro(mensagemDoErro(e)) },
    );
  };
  return (
    <main className="flex min-h-svh items-center justify-center bg-background p-4">
      <form
        noValidate
        onSubmit={enviar}
        className="w-full max-w-sm space-y-4 rounded-xl border bg-card p-6 shadow-lg"
      >
        <h1 className="font-semibold">Criar sua senha</h1>
        {token === "" ? (
          <p role="alert" className="text-sm text-destructive">
            {SEM_VALOR}
          </p>
        ) : (
          <>
            <CamposDaSenha erro={erro} pendente={aceitar.isPending} />
          </>
        )}
      </form>
    </main>
  );
}

function CamposDaSenha({
  erro,
  pendente,
}: {
  erro?: string;
  pendente: boolean;
}) {
  return (
    <>
      <label className="block space-y-1.5">
        <span className="text-xs text-muted-foreground">
          Senha (8 caracteres ou mais)
        </span>
        <Input
          name="senha"
          type="password"
          autoComplete="new-password"
          maxLength={128}
        />
      </label>
      <label className="block space-y-1.5">
        <span className="text-xs text-muted-foreground">Repita a senha</span>
        <Input
          name="confirmacao"
          type="password"
          autoComplete="new-password"
          maxLength={128}
        />
      </label>
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      <Button type="submit" className="w-full" disabled={pendente}>
        {pendente ? "Criando conta..." : "Criar senha e entrar"}
      </Button>
    </>
  );
}
