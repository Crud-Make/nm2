import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  textoDoErro,
  useAnotarConteudo,
  useEditarConteudo,
  type Edicao,
  type NovoConteudo,
} from "../api/conteudos";
import { CANAIS, FORMATOS, daLista, type Canal, type Conteudo, type Formato } from "../rotulos";
import { Janela } from "./janela";

const SELETOR = "h-9 w-full rounded-lg border border-input bg-card px-3 text-sm";
const TEXTO =
  "min-h-[100px] w-full resize-none rounded-lg border border-input bg-card px-3 py-2 text-sm placeholder:text-muted-foreground";

interface Rascunho {
  titulo: string;
  tema: string;
  canal: Canal;
  formato: Formato;
  roteiro: string;
  link: string;
}

function rascunhoDe(conteudo?: Conteudo): Rascunho {
  return {
    titulo: conteudo?.titulo ?? "",
    tema: conteudo?.tema ?? "",
    canal: conteudo?.canal ?? "instagram",
    formato: conteudo?.formato ?? "post",
    roteiro: conteudo?.roteiro ?? "",
    link: conteudo?.link ?? "",
  };
}

function limpo(valor: string): string | undefined {
  const texto = valor.trim();
  return texto === "" ? undefined : texto;
}

function novoDe(r: Rascunho): NovoConteudo {
  return {
    titulo: r.titulo.trim(),
    canal: r.canal,
    formato: r.formato,
    tema: limpo(r.tema),
    roteiro: limpo(r.roteiro),
    link: limpo(r.link),
  };
}

function edicaoDe(r: Rascunho): Edicao {
  return {
    titulo: r.titulo.trim(),
    canal: r.canal,
    formato: r.formato,
    tema: r.tema.trim(),
    roteiro: r.roteiro.trim(),
    link: r.link.trim(),
  };
}

function useGravar(conteudo: Conteudo | undefined, rascunho: Rascunho, aoSucesso: () => void) {
  const [chave] = useState(() => crypto.randomUUID());
  const [erro, setErro] = useState<string>();
  const anotar = useAnotarConteudo();
  const editar = useEditarConteudo();
  const falha = (e: unknown) => setErro(textoDoErro(e, "Não foi possível salvar. Tente de novo."));
  const gravar = () => {
    if (rascunho.titulo.trim() === "") {
      setErro("Dê um nome ao conteúdo.");
      return;
    }
    if (conteudo === undefined) {
      anotar.mutate({ novo: novoDe(rascunho), chave }, { onSuccess: aoSucesso, onError: falha });
      return;
    }
    editar.mutate(
      { id: conteudo.id, edicao: edicaoDe(rascunho) },
      { onSuccess: aoSucesso, onError: falha },
    );
  };
  return { gravar, erro, enviando: anotar.isPending || editar.isPending };
}

function Campo(p: { id: string; rotulo: string; children: ReactNode; erro?: string }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={p.id} className="text-xs text-muted-foreground">
        {p.rotulo}
      </Label>
      {p.children}
      {p.erro !== undefined && <p className="text-xs text-destructive">{p.erro}</p>}
    </div>
  );
}

function Textos(p: { rascunho: Rascunho; aoMudar: (p: Partial<Rascunho>) => void; erro?: string }) {
  const titulo = p.erro === "Dê um nome ao conteúdo." ? p.erro : undefined;
  const link = p.erro?.startsWith("Link") === true ? p.erro : undefined;
  return (
    <>
      <Campo id="titulo" rotulo="Sobre o que é" erro={titulo}>
        <Input
          id="titulo"
          name="titulo"
          value={p.rascunho.titulo}
          aria-invalid={titulo !== undefined}
          placeholder="Ex: Quem tem direito à aposentadoria rural"
          className="h-9"
          onChange={(e) => p.aoMudar({ titulo: e.target.value })}
        />
      </Campo>
      <Campo id="tema" rotulo="Área do direito (opcional)">
        <Input
          id="tema"
          name="tema"
          value={p.rascunho.tema}
          placeholder="Ex: Previdenciário"
          className="h-9"
          onChange={(e) => p.aoMudar({ tema: e.target.value })}
        />
      </Campo>
      <Campo id="link" rotulo="Link da publicação (opcional)" erro={link}>
        <Input
          id="link"
          name="link"
          value={p.rascunho.link}
          aria-invalid={link !== undefined}
          placeholder="https://"
          className="h-9"
          onChange={(e) => p.aoMudar({ link: e.target.value })}
        />
      </Campo>
    </>
  );
}

function Listas(p: { rascunho: Rascunho; aoMudar: (p: Partial<Rascunho>) => void }) {
  return (
    <div className="grid grid-cols-2 gap-3">
      <Campo id="canal" rotulo="Onde vai publicar">
        <select
          id="canal"
          name="canal"
          className={SELETOR}
          value={p.rascunho.canal}
          onChange={(e) => p.aoMudar({ canal: daLista(CANAIS, e.target.value, "instagram") })}
        >
          {(Object.entries(CANAIS) as [Canal, string][]).map(([valor, rotulo]) => (
            <option key={valor} value={valor}>
              {rotulo}
            </option>
          ))}
        </select>
      </Campo>
      <Campo id="formato" rotulo="Formato">
        <select
          id="formato"
          name="formato"
          className={SELETOR}
          value={p.rascunho.formato}
          onChange={(e) => p.aoMudar({ formato: daLista(FORMATOS, e.target.value, "post") })}
        >
          {(Object.entries(FORMATOS) as [Formato, string][]).map(([valor, rotulo]) => (
            <option key={valor} value={valor}>
              {rotulo}
            </option>
          ))}
        </select>
      </Campo>
    </div>
  );
}

function Roteiro(p: { valor: string; aoMudar: (valor: string) => void }) {
  return (
    <Campo id="roteiro" rotulo="Roteiro ou anotações">
      <textarea
        id="roteiro"
        name="roteiro"
        className={TEXTO}
        value={p.valor}
        placeholder="O que você quer explicar para quem assistir"
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </Campo>
  );
}

function Rodape(p: { edicao: boolean; enviando: boolean; erro?: string; aoFechar: () => void }) {
  return (
    <>
      {p.erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {p.erro}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="fantasma" onClick={p.aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" disabled={p.enviando}>
          {p.enviando ? "Salvando..." : p.edicao ? "Salvar" : "Anotar"}
        </Button>
      </div>
    </>
  );
}

interface Props {
  conteudo?: Conteudo;
  aoFechar: () => void;
  aoGravar: (frase: string) => void;
}

export function FormularioConteudo(p: Props) {
  const [rascunho, setRascunho] = useState(() => rascunhoDe(p.conteudo));
  const edicao = p.conteudo !== undefined;
  const { gravar, erro, enviando } = useGravar(p.conteudo, rascunho, () => {
    p.aoGravar(edicao ? "Conteúdo atualizado" : "Conteúdo anotado");
    p.aoFechar();
  });
  const mudar = (parcial: Partial<Rascunho>) => setRascunho((atual) => ({ ...atual, ...parcial }));
  const geral =
    erro !== "Dê um nome ao conteúdo." && erro?.startsWith("Link") !== true ? erro : undefined;
  return (
    <Janela aoFechar={p.aoFechar}>
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-do-conteudo"
        noValidate
        className="relative z-10 max-h-[85vh] w-full max-w-lg space-y-4 overflow-y-auto rounded-lg border bg-card p-6 shadow-flutuante"
        onSubmit={(e) => {
          e.preventDefault();
          gravar();
        }}
      >
        <h2 id="titulo-do-conteudo" className="text-base font-semibold">
          {edicao ? "Editar conteúdo" : "Anotar conteúdo"}
        </h2>
        <Textos rascunho={rascunho} aoMudar={mudar} erro={erro} />
        <Listas rascunho={rascunho} aoMudar={mudar} />
        <Roteiro valor={rascunho.roteiro} aoMudar={(roteiro) => mudar({ roteiro })} />
        <Rodape edicao={edicao} enviando={enviando} erro={geral} aoFechar={p.aoFechar} />
      </form>
    </Janela>
  );
}
