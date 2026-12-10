import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";

import {
  useEnviarFoto,
  useEnviarLogo,
  useEu,
  useRemoverFoto,
  useRemoverLogo,
  useSalvarEscritorio,
  useSalvarNome,
} from "../api/gerais";
import { CampoDeNome } from "./campo-de-nome";
import { Imagem } from "./imagem";
import { TrocarSenha } from "./trocar-senha";

function iniciais(nome: string) {
  return nome
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((parte) => parte[0] ?? "")
    .join("")
    .toUpperCase();
}

function Secao({
  titulo,
  descricao,
  children,
}: {
  titulo: string;
  descricao: string;
  children: ReactNode;
}) {
  return (
    <section className="space-y-4 border-b pb-6 last:border-b-0">
      <div>
        <h2 className="text-base font-semibold">{titulo}</h2>
        <p className="text-sm text-muted-foreground">{descricao}</p>
      </div>
      {children}
    </section>
  );
}

export function TelaGeral() {
  const eu = useEu();
  const [avisoFoto, setAvisoFoto] = useState<string | null>(null);
  const [avisoLogo, setAvisoLogo] = useState<string | null>(null);
  const salvarNome = useSalvarNome();
  const enviarFoto = useEnviarFoto();
  const removerFoto = useRemoverFoto();
  const salvarEscritorio = useSalvarEscritorio();
  const enviarLogo = useEnviarLogo();
  const removerLogo = useRemoverLogo();

  if (eu.isPending)
    return <p className="p-6 text-sm text-muted-foreground">Carregando…</p>;
  if (eu.isError || !eu.data) {
    return (
      <div className="space-y-2 p-6">
        <p role="alert" className="text-sm text-destructive">
          Não deu para carregar seus dados.
        </p>
        <Button variante="contorno" onClick={() => void eu.refetch()}>
          Tentar de novo
        </Button>
      </div>
    );
  }
  const { nome, fotoUrl, papel, escritorio } = eu.data;
  const admin = papel === "admin";
  return (
    <div className="mx-auto max-w-2xl space-y-6 p-6">
      <h1 className="text-xl font-semibold">Geral</h1>
      <Secao
        titulo="Seu perfil"
        descricao="Foto e nome que aparecem para a equipe."
      >
        <Imagem
          url={fotoUrl}
          textoVazio={iniciais(nome)}
          rotulo="Sua foto"
          redonda
          enviar={enviarFoto}
          remover={removerFoto}
          aviso={avisoFoto}
          aoAvisar={setAvisoFoto}
        />
        <CampoDeNome
          key={nome}
          rotulo="Nome"
          inicial={nome}
          salvar={salvarNome}
        />
      </Secao>
      <Secao
        titulo="Escritório"
        descricao={
          admin
            ? "Nome e logo do escritório."
            : "Só o administrador muda o nome e a logo."
        }
      >
        {admin ? (
          <>
            <Imagem
              url={escritorio.logoUrl}
              textoVazio={iniciais(escritorio.nome)}
              rotulo="Logo do escritório"
              enviar={enviarLogo}
              remover={removerLogo}
              aviso={avisoLogo}
              aoAvisar={setAvisoLogo}
            />
            <CampoDeNome
              key={escritorio.nome}
              rotulo="Nome do escritório"
              inicial={escritorio.nome}
              salvar={salvarEscritorio}
            />
          </>
        ) : (
          <div className="flex items-center gap-3">
            {escritorio.logoUrl && (
              <img
                src={escritorio.logoUrl}
                alt="Logo do escritório"
                className="size-10 rounded-lg border object-cover"
              />
            )}
            <p className="text-sm">{escritorio.nome}</p>
          </div>
        )}
      </Secao>
      <Secao titulo="Senha" descricao="Troque a senha de acesso.">
        <TrocarSenha />
      </Secao>
    </div>
  );
}
