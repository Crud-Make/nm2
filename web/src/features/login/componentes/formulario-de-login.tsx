import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { credenciaisInvalidas, useEntrar } from "../api/sessao";
import { mostrarAviso } from "../aviso";
import { salvarSenhaNoNavegador } from "../salvar-senha";

// Mesmo texto para senha errada e conta inexistente (spec 030, cenário 2); em português, pela decisão 004.
const MESMA_MENSAGEM = "E-mail ou senha incorretos.";
const USUARIO_DESCONHECIDO = "Usuário não encontrado.";

// Spec 058 parte B: só o usuário, sem senha. E-mail e senha aparecem só a pedido.
export function FormularioDeLogin({
  comEmail,
  aoPedirEmail,
  aoEntrar,
}: {
  comEmail: boolean;
  aoPedirEmail: () => void;
  aoEntrar: () => void;
}) {
  const [usuario, setUsuario] = useState("");
  const [email, setEmail] = useState("");
  const [senha, setSenha] = useState("");
  const entrada = useEntrar();

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    const formulario = evento.currentTarget;
    entrada.mutate(comEmail ? { email, senha } : { usuario }, {
      onSuccess: () => entrou(aoEntrar, comEmail ? formulario : null),
      onError: (erro) => falhou(erro, comEmail ? MESMA_MENSAGEM : USUARIO_DESCONHECIDO),
    });
  }

  return (
    <form onSubmit={enviar} className="space-y-4">
      {comEmail ? (
        <>
          <CampoEmail valor={email} aoMudar={setEmail} />
          <CampoSenha valor={senha} aoMudar={setSenha} />
        </>
      ) : (
        <CampoUsuario valor={usuario} aoMudar={setUsuario} />
      )}
      <BotaoEntrar entrando={entrada.isPending} />
      {!comEmail && <ComEmailESenha aoAbrir={aoPedirEmail} />}
    </form>
  );
}

function CampoUsuario({ valor, aoMudar }: { valor: string; aoMudar: (valor: string) => void }) {
  return (
    <Campo
      id="usuario"
      rotulo="Usuário"
      tipo="text"
      placeholder="seu usuário"
      valor={valor}
      aoMudar={aoMudar}
      autoComplete="username"
      focar
    />
  );
}

function CampoSenha({ valor, aoMudar }: { valor: string; aoMudar: (valor: string) => void }) {
  return (
    <Campo
      id="password"
      rotulo="Senha"
      tipo="password"
      placeholder="••••••••"
      valor={valor}
      aoMudar={aoMudar}
      autoComplete="current-password"
      minimo={6}
    />
  );
}

function CampoEmail({ valor, aoMudar }: { valor: string; aoMudar: (valor: string) => void }) {
  return (
    <Campo
      id="email"
      rotulo="Email"
      tipo="email"
      placeholder="seu@email.com"
      valor={valor}
      aoMudar={aoMudar}
      autoComplete="username"
      focar
    />
  );
}

function ComEmailESenha({ aoAbrir }: { aoAbrir: () => void }) {
  return (
    <button
      type="button"
      className="block w-full text-center text-sm text-muted-foreground underline-offset-4 hover:text-foreground hover:underline focus-visible:underline focus-visible:outline-none"
      onClick={aoAbrir}
    >
      Entrar com e-mail e senha
    </button>
  );
}

function BotaoEntrar({ entrando }: { entrando: boolean }) {
  return (
    <Button
      type="submit"
      className="h-10 w-full px-8 shadow-[0_1px_2px_hsl(223_100%_58%/0.28),0_8px_18px_-10px_hsl(223_100%_58%/0.6)]"
      disabled={entrando}
    >
      {entrando && <Girando />}
      Entrar
    </Button>
  );
}

// só o modo e-mail e senha tem senha para o navegador guardar
function entrou(aoEntrar: () => void, formulario: HTMLFormElement | null) {
  if (formulario) void salvarSenhaNoNavegador(formulario);
  mostrarAviso({ titulo: "Bem-vindo!", descricao: "Login realizado com sucesso." });
  aoEntrar();
}

function falhou(erro: Error, mensagemDe401: string) {
  mostrarAviso({
    titulo: "Erro ao fazer login",
    descricao: credenciaisInvalidas(erro)
      ? mensagemDe401
      : "Não foi possível entrar agora. Tente de novo em instantes.",
    erro: true,
  });
}

function Girando() {
  return (
    <svg className="mr-2 h-4 w-4 animate-spin" viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path
        d="M21 12a9 9 0 1 1-6.219-8.56"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  );
}

function Campo({
  id,
  rotulo,
  tipo,
  placeholder,
  valor,
  aoMudar,
  autoComplete,
  minimo,
  focar,
}: {
  id: string;
  rotulo: string;
  tipo: "text" | "email" | "password";
  placeholder: string;
  valor: string;
  aoMudar: (valor: string) => void;
  autoComplete: string;
  minimo?: number;
  focar?: boolean;
}) {
  return (
    <div className="space-y-2">
      <Label htmlFor={id}>{rotulo}</Label>
      <Input
        id={id}
        name={id}
        type={tipo}
        placeholder={placeholder}
        value={valor}
        required
        minLength={minimo}
        autoFocus={focar}
        autoComplete={autoComplete}
        className="h-10 bg-background"
        onChange={(evento) => aoMudar(evento.target.value)}
      />
    </div>
  );
}
