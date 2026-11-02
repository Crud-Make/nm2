import { useState } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { textoDoErro, useConferirConteudo } from "../api/conteudos";
import type { Conteudo } from "../rotulos";
import { Janela } from "./janela";

const TEXTO =
  "min-h-[70px] w-full resize-none rounded-lg border border-input bg-card px-3 py-2 text-sm placeholder:text-muted-foreground";

function Explicacao() {
  return (
    <div className="space-y-1.5 rounded-lg border bg-muted/40 p-3 text-xs text-muted-foreground">
      <p className="font-medium text-foreground">Quem julga é você, não o sistema.</p>
      <p>
        O NM ONE não avalia se o conteúdo está dentro do Código de Ética — ele só guarda o registro
        de que alguém do escritório conferiu, quem foi e quando. Se um dia isso for questionado, o
        registro existe.
      </p>
    </div>
  );
}

interface Props {
  conteudo: Conteudo;
  euId: string;
  admin: boolean;
  aoFechar: () => void;
  aoGravar: (frase: string) => void;
}

function Observacao(p: { valor: string; obrigatoria: boolean; aoMudar: (valor: string) => void }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor="observacao" className="text-xs text-muted-foreground">
        {p.obrigatoria ? "Observação (obrigatória no próprio conteúdo)" : "Observação (opcional)"}
      </Label>
      <textarea
        id="observacao"
        name="observacao"
        className={TEXTO}
        value={p.valor}
        placeholder="O que foi ajustado, o que foi verificado"
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </div>
  );
}

export function ConferirConteudo(p: Props) {
  const [observacao, setObservacao] = useState("");
  const [erro, setErro] = useState<string>();
  const conferir = useConferirConteudo();
  const registrar = () => {
    conferir.mutate(
      { id: p.conteudo.id, observacao: observacao.trim() },
      {
        onSuccess: () => {
          p.aoGravar("Conferência registrada");
          p.aoFechar();
        },
        onError: (e) => setErro(textoDoErro(e, "Não foi possível registrar a conferência.")),
      },
    );
  };
  return (
    <Janela aoFechar={p.aoFechar}>
      <Formulario
        titulo={p.conteudo.titulo}
        observacao={observacao}
        obrigatoria={p.conteudo.criadoPorId === p.euId && p.admin}
        erro={erro}
        enviando={conferir.isPending}
        aoMudar={setObservacao}
        aoFechar={p.aoFechar}
        aoRegistrar={registrar}
      />
    </Janela>
  );
}

function Formulario(p: {
  titulo: string;
  observacao: string;
  obrigatoria: boolean;
  erro?: string;
  enviando: boolean;
  aoMudar: (valor: string) => void;
  aoFechar: () => void;
  aoRegistrar: () => void;
}) {
  return (
    <form
      role="dialog"
      aria-modal="true"
      aria-labelledby="titulo-da-conferencia"
      className="relative z-10 w-full max-w-md space-y-3 rounded-lg border bg-card p-6 shadow-flutuante"
      onSubmit={(e) => {
        e.preventDefault();
        p.aoRegistrar();
      }}
    >
      <h2 id="titulo-da-conferencia" className="text-base font-semibold">
        Registrar a conferência
      </h2>
      <p className="text-sm font-medium">{p.titulo}</p>
      <Explicacao />
      <Observacao valor={p.observacao} obrigatoria={p.obrigatoria} aoMudar={p.aoMudar} />
      {p.erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {p.erro}
        </p>
      )}
      <Botoes enviando={p.enviando} aoFechar={p.aoFechar} />
    </form>
  );
}

function Botoes(p: { enviando: boolean; aoFechar: () => void }) {
  return (
    <div className="flex justify-end gap-2">
      <Button variante="fantasma" onClick={p.aoFechar}>
        Cancelar
      </Button>
      <Button type="submit" disabled={p.enviando}>
        {p.enviando ? "Registrando..." : "Registrar"}
      </Button>
    </div>
  );
}
