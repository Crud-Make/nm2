import "./tela-de-login.css";

import { useState } from "react";

import { FormularioDeLogin } from "./formulario-de-login";
import { MarcaNmOne } from "./marca";

export function TelaDeLogin({ aoEntrar }: { aoEntrar: () => void }) {
  const [comEmail, setComEmail] = useState(false);
  return (
    <main className="tela-nm-one relative flex min-h-svh items-center justify-center overflow-hidden p-4">
      <div className="relative z-10 w-full max-w-md space-y-8">
        <Cabecalho />
        <Cartao comEmail={comEmail} aoPedirEmail={() => setComEmail(true)} aoEntrar={aoEntrar} />
      </div>
    </main>
  );
}

function Cabecalho() {
  return (
    <div className="space-y-3 text-center">
      <div className="flex items-center justify-center">
        <MarcaNmOne />
      </div>
      <h1
        className="text-3xl"
        style={{
          fontFamily: "'Outfit Variable', Outfit, 'Segoe UI', sans-serif",
          fontWeight: 500,
          letterSpacing: "0.04em",
          wordSpacing: "0.02em",
          lineHeight: 1.1,
        }}
      >
        NM ONE
      </h1>
      <p className="text-xs tracking-[0.18em] text-muted-foreground uppercase">
        Soluções Corporativas de Escritório e Tecnologia
      </p>
    </div>
  );
}

function Cartao({
  comEmail,
  aoPedirEmail,
  aoEntrar,
}: {
  comEmail: boolean;
  aoPedirEmail: () => void;
  aoEntrar: () => void;
}) {
  return (
    <section className="cartao-login rounded-xl border bg-card text-foreground shadow-[0_2px_4px_hsl(216_40%_20%/0.07),0_28px_60px_-30px_hsl(216_60%_20%/0.65)]">
      <header className="flex flex-col space-y-1 p-6">
        <h2 className="text-2xl leading-none font-semibold tracking-tight">Entrar</h2>
        <p className="text-sm text-muted-foreground">
          {comEmail
            ? "Introduza o seu e-mail e senha para aceder"
            : "Introduza o seu usuário para aceder"}
        </p>
      </header>
      <div className="p-6 pt-0">
        <FormularioDeLogin comEmail={comEmail} aoPedirEmail={aoPedirEmail} aoEntrar={aoEntrar} />
      </div>
    </section>
  );
}
