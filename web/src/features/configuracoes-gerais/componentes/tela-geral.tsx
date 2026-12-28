import { useState, type ReactNode } from "react";

import type { components } from "@/api/esquema";
import { AvatarDaPessoa, iniciais } from "@/ui/avatar-da-pessoa";
import { Button } from "@/ui/button";
import { AvisoDeFalha } from "@/ui/estado";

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
import { EscolhaDeAvatar } from "./escolha-de-avatar";
import { Imagem } from "./imagem";
import { TrocarSenha } from "./trocar-senha";

type Eu = components["schemas"]["Eu"];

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
    <section className="min-w-0 space-y-3 rounded-md border bg-card p-3">
      <div>
        <h2 className="text-sm font-semibold">{titulo}</h2>
        <p className="text-xs text-muted-foreground">{descricao}</p>
      </div>
      {children}
    </section>
  );
}

function Perfil({ eu }: { eu: Eu }) {
  const [aviso, setAviso] = useState<string | null>(null);
  const salvarNome = useSalvarNome();
  const enviarFoto = useEnviarFoto();
  const removerFoto = useRemoverFoto();
  const { nome, fotoUrl, avatar } = eu;
  return (
    <Secao titulo="Seu perfil" descricao="Foto ou avatar e nome que aparecem para a equipe.">
      <div className="flex flex-wrap items-start gap-x-6 gap-y-3">
        <Imagem
          url={fotoUrl}
          textoVazio={iniciais(nome)}
          vazio={<AvatarDaPessoa nome={nome} avatar={avatar} tamanho={64} className="border" />}
          rotulo="Sua foto"
          redonda
          enviar={enviarFoto}
          remover={removerFoto}
          aviso={aviso}
          aoAvisar={setAviso}
        />
        <EscolhaDeAvatar atual={avatar} temFoto={fotoUrl !== undefined} />
      </div>
      <CampoDeNome key={nome} rotulo="Nome" inicial={nome} salvar={salvarNome} />
    </Secao>
  );
}

function LogoEditavel({ escritorio }: { escritorio: Eu["escritorio"] }) {
  const [aviso, setAviso] = useState<string | null>(null);
  const salvarEscritorio = useSalvarEscritorio();
  const enviarLogo = useEnviarLogo();
  const removerLogo = useRemoverLogo();
  return (
    <>
      <Imagem
        url={escritorio.logoUrl}
        textoVazio={iniciais(escritorio.nome)}
        rotulo="Logo do escritório"
        enviar={enviarLogo}
        remover={removerLogo}
        aviso={aviso}
        aoAvisar={setAviso}
      />
      <CampoDeNome
        key={escritorio.nome}
        rotulo="Nome do escritório"
        inicial={escritorio.nome}
        salvar={salvarEscritorio}
      />
    </>
  );
}

function Escritorio({ eu }: { eu: Eu }) {
  const admin = eu.papel === "admin";
  const { escritorio } = eu;
  return (
    <Secao
      titulo="Escritório"
      descricao={admin ? "Nome e logo do escritório." : "Só o administrador muda o nome e a logo."}
    >
      {admin ? (
        <LogoEditavel escritorio={escritorio} />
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
  );
}

export function TelaGeral() {
  const eu = useEu();
  if (eu.isPending) return <p className="p-6 text-sm text-muted-foreground">Carregando…</p>;
  if (eu.isLoadingError || !eu.data) {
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
  return (
    <div className="max-w-5xl space-y-3 px-4 py-3">
      <h1 className="text-xl font-semibold">Geral</h1>
      <AvisoDeFalha consulta={eu} />
      {/* perfil à esquerda; escritório e senha empilhados à direita */}
      <div className="grid items-start gap-3 lg:grid-cols-2">
        <Perfil eu={eu.data} />
        <div className="space-y-3">
          <Escritorio eu={eu.data} />
          <Secao titulo="Senha" descricao="Troque a senha de acesso.">
            <TrocarSenha />
          </Secao>
        </div>
      </div>
    </div>
  );
}
