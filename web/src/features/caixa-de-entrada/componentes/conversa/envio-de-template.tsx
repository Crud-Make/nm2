import { useState } from "react";

import type { Template } from "@/api/tipos";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useTemplatesAprovados } from "../../api/templates";
import {
  previaDoTemplate,
  valoresLimpos,
  variaveisCompletas,
} from "../../regras/template";
import type { Enviar } from "./use-envio-da-conversa";

interface Props {
  bloqueado: boolean;
  enviar: Enviar;
  aoFechar: () => void;
}

// escolhe entre os aprovados, preenche as variáveis que o template declara e vê a prévia
export function EnvioDeTemplate({ bloqueado, enviar, aoFechar }: Props) {
  const consulta = useTemplatesAprovados(true);
  const [escolhido, setEscolhido] = useState<Template>();
  return (
    <section
      aria-label="Enviar template"
      className="mx-auto mt-3 max-w-xl space-y-3 text-left"
    >
      {consulta.isPending ? (
        <Carregando rotulo="Lendo os templates aprovados">
          <Esqueleto className="h-16 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler os templates da Meta."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <p>
          Nenhum template aprovado. Peça a um admin para criar um em Conexões,
          Templates.
        </p>
      ) : escolhido === undefined ? (
        <ListaDeAprovados templates={consulta.data} aoEscolher={setEscolhido} />
      ) : (
        <FormularioDeEnvio
          template={escolhido}
          bloqueado={bloqueado}
          enviar={enviar}
          aoTrocar={() => setEscolhido(undefined)}
          aoEnviado={aoFechar}
        />
      )}
      {escolhido === undefined && (
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      )}
    </section>
  );
}

function ListaDeAprovados({
  templates,
  aoEscolher,
}: {
  templates: Template[];
  aoEscolher: (t: Template) => void;
}) {
  return (
    <ul aria-label="Templates aprovados" className="divide-y border-y bg-card">
      {templates.map((t) => (
        <li key={t.id}>
          <button
            type="button"
            onClick={() => aoEscolher(t)}
            className="block w-full px-3 py-2 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
          >
            <span className="font-medium">{t.nome}</span>
            <span className="ml-2 text-xs text-muted-foreground tabular-nums">
              {t.idioma}
            </span>
            <span className="line-clamp-1 block text-xs text-texto-2">
              {t.texto}
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}

interface PropsDoFormulario {
  template: Template;
  bloqueado: boolean;
  enviar: Enviar;
  aoTrocar: () => void;
  aoEnviado: () => void;
}

function FormularioDeEnvio({
  template,
  bloqueado,
  enviar,
  aoTrocar,
  aoEnviado,
}: PropsDoFormulario) {
  const [valores, setValores] = useState<Record<string, string>>({});
  const previa = previaDoTemplate(template, valores);
  function mandar() {
    enviar({
      tipo: "template",
      templateId: template.id,
      variaveis: valoresLimpos(template, valores),
      texto: previa,
      confirmarBloqueado: bloqueado ? true : undefined,
    });
    aoEnviado();
  }
  return (
    <div className="space-y-3">
      <p className="text-sm font-medium">
        {template.nome}{" "}
        <span className="text-xs text-muted-foreground">{template.idioma}</span>
      </p>
      <CamposDasVariaveis
        template={template}
        valores={valores}
        aoMudar={setValores}
      />
      <p
        aria-label="Prévia"
        className="rounded-lg border bg-card p-3 text-sm whitespace-pre-wrap"
      >
        {previa}
      </p>
      <div className="flex gap-2">
        <Button
          disabled={!variaveisCompletas(template, valores)}
          onClick={mandar}
        >
          {bloqueado ? "Enviar mesmo assim" : "Enviar template"}
        </Button>
        <Button variante="fantasma" onClick={aoTrocar}>
          Trocar template
        </Button>
      </div>
    </div>
  );
}

interface PropsDosCampos {
  template: Template;
  valores: Record<string, string>;
  aoMudar: (valores: Record<string, string>) => void;
}

function CamposDasVariaveis({ template, valores, aoMudar }: PropsDosCampos) {
  return template.variaveis.map((v) => (
    <div key={v.nome} className="space-y-1">
      <Label htmlFor={`var-${v.nome}`}>{`Valor de {{${v.nome}}}`}</Label>
      <Input
        id={`var-${v.nome}`}
        placeholder={v.exemplo}
        value={valores[v.nome] ?? ""}
        onChange={(e) => aoMudar({ ...valores, [v.nome]: e.target.value })}
      />
    </div>
  ));
}
