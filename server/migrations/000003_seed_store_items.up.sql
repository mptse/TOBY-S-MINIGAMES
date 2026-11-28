-- Seed inicial idempotente de recompensas para la tienda virtual (Etapa 5)

INSERT INTO items (game_id, item_name, desc_item, price, metadata, categoria_slug)
VALUES
    (NULL, 'Toby Dorado', 'Avatar exclusivo de Toby con acabado dorado brillante', 50, '{"asset_path": "avatar_toby_gold.png"}'::jsonb, 'avatar'),
    (NULL, 'Toby Espacial', 'Avatar de Toby equipado con traje de astronauta', 80, '{"asset_path": "avatar_toby_space.png"}'::jsonb, 'avatar'),
    (NULL, 'Marco Campeón', 'Marco dorado para destacar tu tarjeta de perfil', 40, '{"color": "#FFD700", "border_style": "solid"}'::jsonb, 'frame'),
    (NULL, 'Marco Neón', 'Marco cibernético con resplandor cian', 60, '{"color": "#00F5D4", "border_style": "glow"}'::jsonb, 'frame'),
    (NULL, 'Tema Retro Arcade', 'Paleta visual inspirada en máquinas arcade clásicas', 100, '{"theme_id": "retro-arcade", "accent": "#FF2E63"}'::jsonb, 'theme'),
    (NULL, 'Tema Bosque Nocturno', 'Paleta oscura relajante con tonos esmeralda', 120, '{"theme_id": "night-forest", "accent": "#10B981"}'::jsonb, 'theme')
ON CONFLICT (item_name) DO NOTHING;
