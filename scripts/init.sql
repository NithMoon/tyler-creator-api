-- Crear tabla de álbumes
CREATE TABLE IF NOT EXISTS albumes (
    id SERIAL PRIMARY KEY,
    titulo TEXT NOT NULL,
    fecha_lanzamiento DATE NOT NULL
);

-- Crear tabla de canciones
CREATE TABLE IF NOT EXISTS canciones (
    id SERIAL PRIMARY KEY,
    titulo TEXT NOT NULL,
    duracion_segundos INTEGER NOT NULL CHECK(duracion_segundos > 0),
    artistas_invitados JSONB DEFAULT '[]',
    album_id INT REFERENCES albumes(id) ON DELETE CASCADE
);

-- RELLENO (SEED)
INSERT INTO albumes (titulo, fecha_lanzamiento) VALUES 
('Bastard', '2009-12-25'),
('Goblin', '2011-05-10'),
('Wolf', '2013-04-02');

INSERT INTO canciones (titulo, duracion_segundos, artistas_invitados, album_id)
VALUES
    ('Bastard', 366, '["Tyler The Creator"]', 1),
    ('Seven', 197, '["Tyler The Creator"]', 1),
    ('Odd Toddlers', 202, '["Tyler The Creator"]', 1),
    ('French!', 242, '["Tyler The Creator"]', 1),
    ('Blow', 153, '["Tyler The Creator"]', 1),
    ('Pigs Fly', 201, '["Tyler The Creator"]', 1),
    ('Parade', 134, '["Tyler The Creator"]', 1),
    ('Slow it Down', 184, '["Tyler The Creator"]', 1),
    ('AssMilk', 204, '["Tyler The Creator"]', 1),
    ('VCR/WHeels', 197, '["Tyler The Creator"]', 1),
    ('Session', 198, '["Tyler The Creator"]', 1),
    ('Sarah', 268, '["Tyler The Creator"]', 1),
    ('Jack And The Beanstalk', 211, '["Tyler The Creator"]', 1),
    ('Tina', 184, '["Tyler The Creator"]', 1),
    ('Inglorious', 242, '["Tyler The Creator"]', 1),

    ('Goblin', 389, '["Tyler The Creator"]', 2),
    ('Yonkers', 245, '["Tyler The Creator"]', 2),
    ('Radicals', 431, '["Tyler The Creator"]', 2),
    ('She', 248, '["Tyler The Creator", "Frank Ocean"]', 2),
    ('Transylvania', 188, '["Tyler The Creator"]', 2),
    ('Nightmare', 313, '["Tyler The Creator"]', 2),
    ('Tron Cat', 248, '["Tyler The Creator"]', 2),
    ('Her', 199, '["Tyler The Creator"]', 2),
    ('Sandwitches', 271, '["Tyler The Creator", "Hodgy"]', 2),
    ('Fish', 371, '["Tyler The Creator"]', 2),
    ('Analog', 152, '["Tyler The Creator", "Hodgy"]', 2),
    ('B.S.D', 202, '["Tyler The Creator" , "Jasper Dolphin", "Taco"]', 2),
    ('Window', 480, '["Tyler The Creator", "Domo Genesis", "Frank Ocean", "Hodgy", "Mike G"]', 2),
    ('AU79', 204, '["Tyler The Creator"]', 2),
    ('Golden', 226, '["Tyler The Creator"]', 2),
    ('Burger', 209, '["Tyler The Creator", "Hodgy"]', 2),
    ('Untitled 63', 64, '["Tyler The Creator"]', 2),
    ('Steack Sauce', 193, '["Tyler The Creator"]', 2),

    ('Wolf', 389, '["Tyler The Creator"]', 3),
    ('Jamba', 245, '["Tyler The Creator", "Hodgy"]', 3),
    ('Cowboy', 431, '["Tyler The Creator"]', 3),
    ('Awkward', 248, '["Tyler The Creator"]', 3),
    ('Domo23', 188, '["Tyler The Creator"]', 3),
    ('Answer', 313, '["Tyler The Creator"]', 3),
    ('Slater', 248, '["Tyler The Creator", "Frank Ocean"]', 3),
    ('48', 199, '["Tyler The Creator"]', 3),
    ('Colossus', 271, '["Tyler The Creator"]', 3),
    ('PartyIsntOver,Campfire,Bimmer', 371, '["Tyler The Creator", "Frank Ocean", "Laetitia Sadier"]', 3),
    ('IFHY', 152, '["Tyler The Creator", "Pharrell Williams"]', 3),
    ('Pigs', 202, '["Tyler The Creator"]', 3),
    ('Parking Lot', 480, '["Tyler The Creator", "Casey Veggies", "Mike G"]', 3),
    ('Rusty', 204, '["Tyler The Creator", "Domo Genesis", "Earl Sweatshirt"]', 3),
    ('Trashwang', 226, '["Tyler The Creator"]', 3),
    ('Treehome95', 209, '["Tyler The Creator", "Coco O", "Erykah Badu"]', 3),
    ('Tamale', 64, '["Tyler The Creator"]', 3),
    ('Lone', 193, '["Tyler The Creator"]', 3);
    
 