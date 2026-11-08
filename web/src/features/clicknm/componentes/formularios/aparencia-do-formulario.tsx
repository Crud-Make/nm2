import { useRef, useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { ConfigFormulario, EscritasDoFormulario, Formulario } from "../../api/formularios";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

// o limite do contrato para a imagem da capa (x-limites: 5 MB)
const CAPA_MAX = 5 * 1024 * 1024;
// as cores do NM quando o formulário não tem tema (o seletor de cor precisa de um valor)
const COR_PADRAO = { corPrimaria: "#0a5adb", corFundo: "#f8fafc" };

interface Props {
  formulario: Formulario;
  config: ConfigFormulario;
  escritas: Pick<EscritasDoFormulario, "subirCapa" | "apagarCapa">;
  aoMudar: (m: Partial<ConfigFormulario>) => void;
}

// capa, tema, captcha e marca da página pública (spec 055-F2)
export function AparenciaDoFormulario({ formulario, config, escritas, aoMudar }: Props) {
  const capa = config.capa ?? {};
  const textoDaCapa = (m: { titulo?: string; subtitulo?: string }) =>
    aoMudar({ capa: { titulo: capa.titulo, subtitulo: capa.subtitulo, ...m } });
  return (
    <>
      <h2 className="border-t pt-4 text-sm font-medium">Capa e cores</h2>
      <ImagemDaCapa formulario={formulario} escritas={escritas} />
      <Campo rotulo="Título da capa">
        <Input
          value={capa.titulo ?? ""}
          maxLength={120}
          onChange={(e) => textoDaCapa({ titulo: e.target.value || undefined })}
        />
      </Campo>
      <Campo rotulo="Subtítulo da capa">
        <Input
          value={capa.subtitulo ?? ""}
          maxLength={200}
          onChange={(e) => textoDaCapa({ subtitulo: e.target.value || undefined })}
        />
      </Campo>
      <Tema tema={config.tema} aoMudar={(tema) => aoMudar({ tema })} />
      <Caixa
        rotulo="Pedir a verificação contra robôs no envio (captcha)"
        marcado={config.captchaLigado === true}
        aoMudar={(captchaLigado) => aoMudar({ captchaLigado })}
      />
      <Caixa
        rotulo="Esconder o rodapé “Feito com NM”"
        marcado={config.escondeMarca === true}
        aoMudar={(escondeMarca) => aoMudar({ escondeMarca })}
      />
    </>
  );
}

function Campo({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <label className="flex flex-col gap-1 text-[13px]">
      {rotulo}
      {children}
    </label>
  );
}

function Caixa(p: { rotulo: string; marcado: boolean; aoMudar: (v: boolean) => void }) {
  return (
    <label className="flex items-center gap-2 text-sm">
      <input type="checkbox" checked={p.marcado} onChange={(e) => p.aoMudar(e.target.checked)} />
      {p.rotulo}
    </label>
  );
}

type ImagemProps = Pick<Props, "formulario" | "escritas">;

// a imagem grava na hora pela rota da capa; o temImagem vem do servidor
function ImagemDaCapa({ formulario, escritas }: ImagemProps) {
  const [grande, setGrande] = useState(false);
  const { subirCapa, apagarCapa } = escritas;
  const tem = formulario.config.capa?.temImagem === true;
  const ocupado = subirCapa.isPending || apagarCapa.isPending;
  const escolher = (arquivo: File | undefined) => {
    if (arquivo === undefined) return;
    setGrande(arquivo.size > CAPA_MAX);
    if (arquivo.size <= CAPA_MAX) subirCapa.mutate({ id: formulario.id, arquivo });
  };
  const erro = grande
    ? "Imagem maior que 5 MB. Escolha uma imagem menor."
    : mensagemDoErro(subirCapa.error ?? apagarCapa.error);
  return (
    <div className="flex flex-col gap-2">
      <Miniatura formulario={formulario} tem={tem} />
      <div className="flex flex-wrap gap-2">
        <EscolherImagem
          rotulo={
            subirCapa.isPending ? "Enviando a imagem…" : tem ? "Trocar imagem" : "Subir imagem"
          }
          ocupado={ocupado}
          aoEscolher={escolher}
        />
        {tem && (
          <Button
            variante="fantasma"
            className="text-destructive"
            disabled={ocupado}
            onClick={() => apagarCapa.mutate(formulario.id)}
          >
            Apagar imagem
          </Button>
        )}
      </div>
      <ErroPerto texto={erro} />
    </div>
  );
}

interface EscolherProps {
  rotulo: string;
  ocupado: boolean;
  aoEscolher: (arquivo: File | undefined) => void;
}

function EscolherImagem({ rotulo, ocupado, aoEscolher }: EscolherProps) {
  const seletor = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={seletor}
        type="file"
        accept="image/*"
        aria-label="Imagem da capa"
        className="hidden"
        onChange={(e) => {
          aoEscolher(e.target.files?.[0]);
          e.target.value = "";
        }}
      />
      <Button variante="contorno" disabled={ocupado} onClick={() => seletor.current?.click()}>
        {rotulo}
      </Button>
    </>
  );
}

// a imagem só é servida pelo link público, então aparece com o formulário publicado
function Miniatura({ formulario, tem }: { formulario: Formulario; tem: boolean }) {
  if (!tem) return <p className="text-[13px] text-muted-foreground">Sem imagem na capa.</p>;
  if (!formulario.publicado) {
    return (
      <p className="text-[13px] text-muted-foreground">
        A capa tem imagem; ela aparece aqui com o formulário publicado.
      </p>
    );
  }
  const versao = encodeURIComponent(formulario.atualizadoEm);
  return (
    <img
      src={`/v1/publico/formulario/${encodeURIComponent(formulario.token)}/capa?v=${versao}`}
      alt="Imagem da capa"
      className="max-h-32 w-fit rounded-lg border object-cover"
    />
  );
}

type TemaDoFormulario = ConfigFormulario["tema"];

function Tema(p: { tema: TemaDoFormulario; aoMudar: (tema: TemaDoFormulario) => void }) {
  const tema = p.tema ?? {};
  const cor = (chave: "corPrimaria" | "corFundo", rotulo: string) => (
    <label className="flex items-center gap-2 text-sm">
      <input
        type="color"
        className="h-9 w-12 rounded border border-input bg-card"
        value={tema[chave] ?? COR_PADRAO[chave]}
        onChange={(e) => p.aoMudar({ ...tema, [chave]: e.target.value.toLowerCase() })}
      />
      {rotulo}
      {tema[chave] === undefined && <span className="text-muted-foreground">(padrão)</span>}
    </label>
  );
  return (
    <div className="flex flex-wrap items-center gap-4">
      {cor("corPrimaria", "Cor do botão")}
      {cor("corFundo", "Cor do fundo")}
      {p.tema !== undefined && (
        <Button variante="fantasma" className="h-8" onClick={() => p.aoMudar(undefined)}>
          Voltar às cores padrão
        </Button>
      )}
    </div>
  );
}
