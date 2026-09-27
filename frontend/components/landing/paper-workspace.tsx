export function PaperWorkspace() {
  return (
    <svg
      className="h-auto w-full"
      viewBox="0 0 720 640"
      role="img"
      aria-labelledby="paper-workspace-title paper-workspace-description"
    >
      <title id="paper-workspace-title">A folded-paper team workspace</title>
      <desc id="paper-workspace-description">
        Three small figures gather around a shared table inside a green paper pavilion,
        beside a pink paper tree.
      </desc>

      <defs>
        <filter id="scene-shadow" x="-30%" y="-30%" width="160%" height="160%">
          <feGaussianBlur stdDeviation="16" />
        </filter>
        <filter id="soft-shadow" x="-30%" y="-30%" width="160%" height="160%">
          <feGaussianBlur stdDeviation="5" />
        </filter>
      </defs>

      <ellipse
        cx="376"
        cy="533"
        rx="270"
        ry="52"
        fill="#31584f"
        opacity="0.13"
        filter="url(#scene-shadow)"
      />

      <g className="paper-scene__object">
        <path d="M91 423 353 277l278 147-264 151Z" fill="#e4ece7" />
        <path d="m91 423 276 152v18L91 441Z" fill="#c1d2c9" />
        <path d="m367 575 264-151v18L367 593Z" fill="#9db9ad" />
        <path d="m116 424 238-132 249 132-240 136Z" fill="#f1f3ed" />

        <g>
          <path d="m211 234 154-82 163 87-162 92Z" fill="#d6e3dd" />
          <path d="m211 234 155 97v157l-155-91Z" fill="#b8cec4" />
          <path d="m366 331 162-92v157l-162 92Z" fill="#779c8d" />
          <path d="m211 234 154-82v18l-136 74Z" fill="#eef2ed" />
          <path d="m365 152 163 87-18 10-145-77Z" fill="#a8c0b5" />

          <path d="m244 271 91 55v105l-91-53Z" fill="#dfe9e4" />
          <path d="m397 330 98-56v105l-98 56Z" fill="#9cb7ab" />

          <path d="m272 292 36 21v47l-36-21Z" fill="#f8faf7" />
          <path d="m280 309 20 12" stroke="#d99783" strokeWidth="5" strokeLinecap="round" />
          <path d="m280 322 14 8" stroke="#9bb7ac" strokeWidth="4" strokeLinecap="round" />

          <path d="m426 317 39-22v49l-39 22Z" fill="#f8faf7" />
          <path d="m435 326 21-12" stroke="#d99baa" strokeWidth="5" strokeLinecap="round" />
          <path d="m435 339 15-9" stroke="#b7ccbf" strokeWidth="4" strokeLinecap="round" />
        </g>

        <g>
          <path d="m235 390 135-74 145 78-140 80Z" fill="#31584f" />
          <path d="m235 390 140 84v31l-140-82Z" fill="#24463f" />
          <path d="m375 474 140-80v31l-140 80Z" fill="#193b35" />
          <path d="m256 395 115-62 122 64-119 68Z" fill="#426b60" />

          <path d="m344 338 43-23 46 24-45 26Z" fill="#f5f1e9" />
          <path d="m344 338 44 27v8l-44-26Z" fill="#d9d7ce" />
          <path d="m388 365 45-26v8l-45 26Z" fill="#c4c8bf" />
          <path d="m367 340 17-9 19 10-18 10Z" fill="#d99baa" />

          <path d="m277 383 28-15 31 16-30 17Z" fill="#f6f2ea" />
          <path d="m449 379 28-16 31 16-30 18Z" fill="#f6f2ea" />
        </g>

        <g>
          <ellipse cx="300" cy="344" rx="11" ry="6" fill="#17352f" opacity="0.18" filter="url(#soft-shadow)" />
          <circle cx="299" cy="321" r="10" fill="#d9a282" />
          <path d="m288 331 13-7 13 8-2 41-24-1Z" fill="#e3a94a" />
          <path d="m288 372 11 6-10 27-8-4Z" fill="#24463f" />
          <path d="m312 373-11 6 11 27 8-5Z" fill="#31584f" />

          <circle cx="468" cy="334" r="10" fill="#a96f58" />
          <path d="m456 344 13-7 13 9-3 39-23-1Z" fill="#d99baa" />
          <path d="m456 383 11 7-9 27-9-4Z" fill="#294d45" />
          <path d="m479 384-11 6 11 27 8-5Z" fill="#31584f" />

          <circle cx="385" cy="290" r="10" fill="#c98d6d" />
          <path d="m373 300 13-7 13 8-2 35-23 1Z" fill="#f0e7d5" />
          <path d="m374 336 11 5-7 26-9-3Z" fill="#d9826e" />
          <path d="m397 335-11 6 10 25 8-5Z" fill="#c9705e" />
        </g>

        <g>
          <path d="m557 430 17-113 14 3-12 113Z" fill="#7b644e" />
          <path d="m571 325-26-48 8-4 25 40Z" fill="#8e7359" />
          <path d="m578 317 28-48 8 5-29 52Z" fill="#765d49" />
          <path d="m540 281 44-20-12 39Z" fill="#d996a6" />
          <path d="m584 261 46 20-47 17Z" fill="#e3a7b4" />
          <path d="m547 239 39 22-46 20Z" fill="#edbdc5" />
          <path d="m587 223 28 40-50-3Z" fill="#d88c9d" />
          <path d="m618 243 25 45-42-13Z" fill="#efc6cd" />
          <path d="m539 263-21 35 34-12Z" fill="#d68194" />
          <path d="m567 202 27 30-42 10Z" fill="#e6aeb9" />
          <path d="m619 282 13 42-35-24Z" fill="#ce7d90" />
        </g>

        <g>
          <path d="m151 425 36-21 38 20-37 22Z" fill="#f0c16d" />
          <path d="m151 425 37 21v29l-37-21Z" fill="#dca84c" />
          <path d="m188 446 37-22v29l-37 22Z" fill="#bc8734" />
          <path d="m165 413 22-13 23 13-23 14Z" fill="#f7d48d" />
        </g>

        <g fill="#31584f">
          <path d="m588 425 8-5 8 5-8 5Z" />
          <path d="m610 440 7-4 7 4-7 4Z" opacity="0.72" />
          <path d="m132 451 6-4 7 4-7 4Z" opacity="0.6" />
        </g>
      </g>
    </svg>
  );
}
