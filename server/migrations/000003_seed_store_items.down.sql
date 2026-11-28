-- Reversión del seed inicial de recompensas de la tienda

DELETE FROM items
WHERE item_name IN (
    'Toby Dorado',
    'Toby Espacial',
    'Marco Campeón',
    'Marco Neón',
    'Tema Retro Arcade',
    'Tema Bosque Nocturno'
);
