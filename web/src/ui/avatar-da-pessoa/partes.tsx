import { TINTA, type Cores } from "./tipos";

// rosto redondo de 64×64: ombros, pescoço, orelhas, cabeça, olhos de ponto, bochecha e sorriso
export function Rosto({ pele, roupa }: Cores) {
  return (
    <>
      <path d="M9 66 C9 51 19 45 32 45 C45 45 55 51 55 66 Z" fill={roupa} />
      <path
        d="M26 50 L32 56 L38 50"
        fill="none"
        stroke="#ffffff"
        strokeOpacity={0.55}
        strokeWidth={1.6}
      />
      <rect x={27} y={37} width={10} height={10} rx={4} fill={pele} />
      <rect x={27} y={37} width={10} height={4} fill={TINTA} opacity={0.08} />
      <circle cx={19.5} cy={29} r={3.2} fill={pele} />
      <circle cx={44.5} cy={29} r={3.2} fill={pele} />
      <ellipse cx={32} cy={28} rx={12.8} ry={13.6} fill={pele} />
      <circle cx={27} cy={29} r={1.7} fill={TINTA} />
      <circle cx={37} cy={29} r={1.7} fill={TINTA} />
      <circle cx={27.6} cy={28.4} r={0.5} fill="#ffffff" />
      <circle cx={37.6} cy={28.4} r={0.5} fill="#ffffff" />
      <ellipse cx={24} cy={33.2} rx={2.3} ry={1.4} fill="#f08a8a" opacity={0.35} />
      <ellipse cx={40} cy={33.2} rx={2.3} ry={1.4} fill="#f08a8a" opacity={0.35} />
      <path
        d="M29.2 34.4 Q32 37.2 34.8 34.4"
        fill="none"
        stroke={TINTA}
        strokeWidth={1.4}
        strokeLinecap="round"
      />
    </>
  );
}

export function Oculos({ cor = TINTA, redondos = false }: { cor?: string; redondos?: boolean }) {
  const raio = redondos ? 4.2 : 3.6;
  return (
    <g fill="none" stroke={cor} strokeWidth={1.3}>
      {redondos ? (
        <>
          <circle cx={27} cy={29} r={raio} />
          <circle cx={37} cy={29} r={raio} />
        </>
      ) : (
        <>
          <rect x={22.6} y={25.8} width={8.8} height={6.6} rx={2.4} />
          <rect x={32.6} y={25.8} width={8.8} height={6.6} rx={2.4} />
        </>
      )}
      <path d="M31.4 28.6 Q32 27.8 32.6 28.6" />
    </g>
  );
}

// cabelo curto de lado: serve de base para vários
export function CabeloCurto({ cabelo }: Cores) {
  return (
    <path
      d="M19 28 C17.5 16 24 11.5 32.5 11.5 C41 11.5 47 16 45 28 C44 22 41 19.5 37 19 C32 20.5 25 20 21.5 21.5 C20 23.5 19.5 25.5 19 28 Z"
      fill={cabelo}
    />
  );
}
