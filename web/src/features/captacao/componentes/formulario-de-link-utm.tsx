import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useCriarLinkUtm, type LinkUtm, type NovoLinkUtm } from "../api/links-utm";

// lista fixa do NM ONE (src/lib/constants.ts:43)
export const MEDIUMS = [
  "social",
  "cpc",
  "cpm",
  "email",
  "affiliate",
  "referral",
  "organic",
  "video",
  "display",
] as const;

const VAZIO: NovoLinkUtm = { utmSource: "", utmMedium: "", utmCampaign: "", whatsapp: "" };

function montarCorpo(f: NovoLinkUtm): NovoLinkUtm {
  const corpo: NovoLinkUtm = {
    utmSource: f.utmSource.trim(),
    utmMedium: f.utmMedium,
    utmCampaign: f.utmCampaign.trim(),
    whatsapp: f.whatsapp.trim(),
  };
  if (f.utmTerm?.trim()) corpo.utmTerm = f.utmTerm.trim();
  if (f.utmContent?.trim()) corpo.utmContent = f.utmContent.trim();
  return corpo;
}

export function FormularioDeLinkUtm({ aoGerar }: { aoGerar: (link: LinkUtm) => void }) {
  const criar = useCriarLinkUtm();
  const [f, setF] = useState<NovoLinkUtm>(VAZIO);
  const mudar: Mudar = (campo) => (valor) => setF((atual) => ({ ...atual, [campo]: valor }));
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    criar.mutate(montarCorpo(f), {
      onSuccess: (link) => {
        aoGerar(link);
        setF(VAZIO);
      },
    });
  };
  return (
    <form onSubmit={enviar} className="max-w-md space-y-4" aria-label="Gerar link UTM">
      <CamposDoLink f={f} mudar={mudar} />
      {criar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {ehStatus(criar.error, 422)
            ? "Confira os campos: source, medium, campaign e um número do Brasil são obrigatórios."
            : "Não foi possível gerar o link. Tente de novo."}
        </p>
      )}
      <Button type="submit" disabled={criar.isPending}>
        {criar.isPending ? "Gerando…" : "Gerar link"}
      </Button>
    </form>
  );
}

interface PropsDoCampo {
  id: string;
  rotulo: string;
  exemplo: string;
  valor: string;
  aoMudar: (valor: string) => void;
  obrigatorio?: boolean;
}

function Campo({ id, rotulo, exemplo, valor, aoMudar, obrigatorio = false }: PropsDoCampo) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{rotulo}</Label>
      <Input
        id={id}
        required={obrigatorio}
        placeholder={exemplo}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

type Mudar = (campo: keyof NovoLinkUtm) => (valor: string) => void;

type Texto = "utmSource" | "utmCampaign" | "utmTerm" | "utmContent" | "whatsapp";

const TEXTOS: { campo: Texto; rotulo: string; exemplo: string; obrigatorio: boolean }[] = [
  {
    campo: "utmCampaign",
    rotulo: "UTM Campaign",
    exemplo: "lancamento_produto, black_friday",
    obrigatorio: true,
  },
  {
    campo: "utmTerm",
    rotulo: "UTM Term (opcional)",
    exemplo: "palavra-chave específica",
    obrigatorio: false,
  },
  {
    campo: "utmContent",
    rotulo: "UTM Content (opcional)",
    exemplo: "banner_topo",
    obrigatorio: false,
  },
  {
    campo: "whatsapp",
    rotulo: "Número do WhatsApp",
    exemplo: "(11) 99999-9999",
    obrigatorio: true,
  },
];

function CamposDoLink({ f, mudar }: { f: NovoLinkUtm; mudar: Mudar }) {
  return (
    <>
      <Campo
        id="utm-source"
        rotulo="UTM Source"
        exemplo="instagram, youtube, google"
        valor={f.utmSource}
        aoMudar={mudar("utmSource")}
        obrigatorio
      />
      <SeletorDeMedium valor={f.utmMedium} aoMudar={mudar("utmMedium")} />
      {TEXTOS.map((t) => (
        <Campo
          key={t.campo}
          id={`utm-${t.campo}`}
          rotulo={t.rotulo}
          exemplo={t.exemplo}
          valor={f[t.campo] ?? ""}
          aoMudar={mudar(t.campo)}
          obrigatorio={t.obrigatorio}
        />
      ))}
    </>
  );
}

function SeletorDeMedium({ valor, aoMudar }: { valor: string; aoMudar: (v: string) => void }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor="utm-medium">UTM Medium</Label>
      <select
        id="utm-medium"
        required
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        className="h-9 w-full rounded-lg border border-input bg-card px-2 text-sm"
      >
        <option value="">Selecione o medium</option>
        {MEDIUMS.map((m) => (
          <option key={m} value={m}>
            {m}
          </option>
        ))}
      </select>
    </div>
  );
}
