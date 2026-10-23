import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useCriarFonte, useTemplatesAprovados, type NovaFonte } from "../api/fontes";

export function FormularioDeFonte({ aoFechar }: { aoFechar: () => void }) {
  const criar = useCriarFonte();
  const [nome, setNome] = useState("");
  const [templateId, setTemplateId] = useState("");
  const [iaChama, setIaChama] = useState(true);
  const [obrigado, setObrigado] = useState("");
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    criar.mutate(montarCorpo(nome, templateId, iaChama, obrigado), { onSuccess: aoFechar });
  };

  return (
    <form onSubmit={enviar} className="max-w-md space-y-4 border-y py-4" aria-label="Nova fonte">
      <Campo
        id="fonte-nome"
        rotulo="Nome"
        valor={nome}
        max={80}
        exemplo="Site do escritório"
        aoMudar={setNome}
      />
      <SeletorDeTemplate valor={templateId} aoMudar={setTemplateId} />
      <CaixaDaIa valor={iaChama} aoMudar={setIaChama} />
      <Campo
        id="fonte-obrigado"
        rotulo="Página de obrigado (opcional)"
        valor={obrigado}
        max={500}
        exemplo="https://seusite.com.br/obrigado"
        aoMudar={setObrigado}
      />
      <Rodape
        erro={criar.isError}
        invalido={nome.trim() === "" || criar.isPending}
        aoFechar={aoFechar}
      />
    </form>
  );
}

interface PropsDoSeletor {
  valor: string;
  aoMudar: (id: string) => void;
}

function SeletorDeTemplate({ valor, aoMudar }: PropsDoSeletor) {
  const templates = useTemplatesAprovados();
  return (
    <div className="space-y-1.5">
      <Label htmlFor="fonte-template">Template da primeira mensagem</Label>
      <select
        id="fonte-template"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        className="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm"
      >
        <option value="">Nenhum</option>
        {templates.data?.map((t) => (
          <option key={t.id} value={t.id}>
            {t.nome}
          </option>
        ))}
      </select>
      {templates.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível ler os templates aprovados.
        </p>
      )}
    </div>
  );
}

interface PropsDoCampo {
  id: string;
  rotulo: string;
  valor: string;
  max: number;
  exemplo: string;
  aoMudar: (valor: string) => void;
}

function Campo({ id, rotulo, valor, max, exemplo, aoMudar }: PropsDoCampo) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{rotulo}</Label>
      <Input
        id={id}
        value={valor}
        maxLength={max}
        placeholder={exemplo}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

function Rodape(p: { erro: boolean; invalido: boolean; aoFechar: () => void }) {
  const { invalido, aoFechar } = p;
  return (
    <div className="space-y-3">
      {p.erro && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível criar a fonte. Confira o nome e se o template está aprovado.
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={invalido}>
          Criar fonte
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}

function montarCorpo(nome: string, templateId: string, iaChama: boolean, obrigado: string) {
  const corpo: NovaFonte = { nome: nome.trim(), iaChama };
  if (templateId !== "") corpo.templateId = templateId;
  if (obrigado.trim() !== "") corpo.redirecionarPara = obrigado.trim();
  return corpo;
}

function CaixaDaIa({ valor, aoMudar }: { valor: boolean; aoMudar: (v: boolean) => void }) {
  return (
    <label className="flex items-center gap-2 text-sm">
      <input type="checkbox" checked={valor} onChange={(e) => aoMudar(e.target.checked)} />A IA
      chama no WhatsApp
    </label>
  );
}
