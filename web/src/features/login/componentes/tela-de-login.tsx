import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { credenciaisInvalidas, useEntrar } from "../api/sessao";

export function TelaDeLogin({ aoEntrar }: { aoEntrar: () => void }) {
  return (
    <main className="grid min-h-svh place-items-center bg-muted/60 px-4">
      <div className="w-full max-w-sm">
        <div className="mb-8 flex items-center gap-3">
          <span className="grid size-10 place-items-center rounded-xl bg-primary text-sm font-semibold text-primary-foreground">
            NM
          </span>
          <div>
            <p className="font-semibold tracking-tight">NM Atendimento</p>
            <p className="text-sm text-muted-foreground">WhatsApp e Instagram do escritório</p>
          </div>
        </div>
        <div className="rounded-xl border bg-card p-6 shadow-sm">
          <h1 className="text-lg font-semibold tracking-tight">Entrar</h1>
          <p className="mt-1 mb-6 text-sm text-muted-foreground">
            Use o e-mail e a senha que o escritório cadastrou para você.
          </p>
          <FormularioDeLogin aoEntrar={aoEntrar} />
        </div>
      </div>
    </main>
  );
}

function FormularioDeLogin({ aoEntrar }: { aoEntrar: () => void }) {
  const [email, setEmail] = useState("");
  const [senha, setSenha] = useState("");
  const entrada = useEntrar();

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    entrada.mutate({ email, senha }, { onSuccess: aoEntrar });
  }

  return (
    <form onSubmit={enviar} className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="email">E-mail</Label>
        <Input
          id="email"
          type="email"
          autoComplete="username"
          required
          value={email}
          onChange={(evento) => setEmail(evento.target.value)}
        />
      </div>
      <div className="space-y-2">
        <Label htmlFor="senha">Senha</Label>
        <Input
          id="senha"
          type="password"
          autoComplete="current-password"
          required
          value={senha}
          onChange={(evento) => setSenha(evento.target.value)}
        />
      </div>
      {entrada.isError && <MensagemDeErro erro={entrada.error} />}
      <Button type="submit" className="w-full" disabled={entrada.isPending}>
        {entrada.isPending ? "Entrando…" : "Entrar"}
      </Button>
    </form>
  );
}

function MensagemDeErro({ erro }: { erro: Error }) {
  return (
    <p role="alert" className="text-sm text-destructive">
      {credenciaisInvalidas(erro)
        ? "E-mail ou senha incorretos."
        : "Não foi possível entrar agora. Tente de novo em instantes."}
    </p>
  );
}
