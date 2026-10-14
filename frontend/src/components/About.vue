<template>
    <section id="about" class="about">
        <div class="about-image">
            <img src="/images/workstations.png" alt="Современный офис FORMA">
        </div>
        <div class="about-content">
            <h2>Создаём пространства, которые работают на ваш бизнес</h2>
            <p> Мы поставляем современную офисную мебель для корпоративных офисов,
                коворкингов, переговорных зон и ресепшен-площадок по всему Казахстану.
                Каждый проект — индивидуальный подход, проверенные материалы и
                профессиональный монтаж «под ключ».
            </p>
            
        <div class="about-stats">

            <div class="stat">
                <h3>10+</h3>
                <span>лет опыта</span>
            </div>

            <div class="stat">
                <h3>500+</h3>
                <span>реализованных проектов</span>
            </div>

            <div class="stat">
                <h3>1000+</h3>
                <span>довольных клиентов</span>
            </div>

            <div class="stat">
                <h3>20 000+</h3>
                <span>вариантов мебели</span>
            </div>
        </div>
    </div>
    </section>
</template>

<style scoped>
.about {
    display: grid;
    grid-template-columns: 1fr 1fr;
    align-items: center;
    padding: 60px 3%;
    background: #f9f9f9;
    gap: 50px;
}

.about-image img {
    display: block;
    object-fit: cover;
    width: 100%;
    height: auto;
    border-radius: 10px;
}

.about-content h2 {
    font-size: 30px;
    line-height: 1.25;
    margin: 0 0 20  px;
    margin-bottom: 20px;
    color: #191919;
}

.about-content p {
    font-size: 15px;
    line-height: 1.7;
    margin: 0 0 30px;
    color: #777;
}

.about-stats {
    display:grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 20px;
    max-width: 440px;
}

.stat h3 {
    font-size: 34px;
    color: #345bd6;
    margin: 0 0 5px;
}

.stat span {
    font-size: 13px;
    color: #777;
}

/* ===== ПЛАНШЕТ ===== */
@media (max-width: 1024px) {
    .about {
        grid-template-columns: 1fr;
        gap: 30px;
        padding: 60px 3%;
    }

    .about-image img {
        min-height: 400px;
    }

    .about-content h2 {
        font-size: 26px;
    }

    .about-stats {
        gap: 25px;
    }

    .stat h3 {
        font-size: 30px;
    }
}

</style>