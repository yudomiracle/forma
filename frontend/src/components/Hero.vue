<template>
    <section class="hero">
        <div class="hero-content">
            <span class="hero-label">OFFICE FURNITURE</span>
        <h1 class="hero-title">Мебель для офиса,<br />
             в котором хочется <br />
             работать</h1>
        <p class="hero-description">Современные решения для рабочих пространств - от отдельных рабочих мест до комплексного оснащения офиса.</p>
        <div class="hero-buttons">
            <a href="#products" class="primary-btn"> Смотреть товары <i class="bi bi-arrow-right"></i> </a>
            <a href="#about" class="secondary-btn">Оставить заявку</a>
        </div>
        </div>
        <div class="hero-image">
            <img src="/images/hero-image.png" alt="Современный офис с мебелью FORMA" />
        </div>
    </section>
</template>


<style scoped>
/* ===== HERO SECTION ===== */

.hero {
  display: grid;
  grid-template-columns: 50% 50%;
  width: 100%;
  min-height: 900px;
  padding-top: 10px;
  background: #ffffff;
  box-sizing: border-box;
}


/* ===== ЛЕВАЯ ЧАСТЬ ===== */

.hero-label {
  display: block;
  margin-bottom: 12px;
  font-size: 15px;
  font-weight: 700;
  color: #3158d8;
  letter-spacing: 0.3px;
  padding-left: 100px;
}

.hero-content {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: center;
  padding: 70px 6.2%;
  box-sizing: border-box;
  padding-left: 100px;
}

.hero-content h1 {
  max-width: 100%;
  margin: 0 0 20px;
  font-size: clamp(34px, 4vw, 54px);
  font-weight: 700;
  line-height: 1.12;
  letter-spacing: -1.5px;
  color: #1d1d1d;
  padding-left: 100px;
}


.hero-content p {
  max-width: 370px;
  margin: 0 0 30px;
  font-size: 15px;
  font-weight: 400;
  line-height: 1.65;
  color: #777777;
  padding-left: 100px;
}

/* ===== КНОПКИ ===== */

.hero-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  padding-left: 100px;
  margin-top: 0px;
}

.hero-buttons a {
  display: inline-flex;
  justify-content: center;
  align-items: center;
  width: 150px;
  min-height: 0;
  height: 47px;
  padding: 0 18px;
  border-radius: 11px;
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  transition: 0.2s ease;
}

.primary-btn {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    background: #3158d8;
    color: #ffffff;
    border: 1px solid #3158d8;
}

.primary-btn:hover {
  background: #2447bb;
}

.secondary-btn {
  background: #ffffff;
  color: #333333;
  border: 1px solid #dddddd;
}

.secondary-btn:hover {
  background: #f5f5f5;
}

/* ===== ПРАВАЯ ЧАСТЬ: ФОТО ===== */

.hero-image {
  width: 100%;
  height: 100%;
  min-height: 665px;
  overflow: hidden;
}

.hero-image img {
  display: block;
  width: 100%;
  height: 100%;
  min-height: 665px;
  object-fit: cover;
  object-position: center;
  border-radius: 0;
}

/* ===== ПЛАНШЕТ ===== */

@media (max-width: 1024px) {
  .hero {
    min-height: 600px;
  }

  .hero-content {
    padding: 45px 7%;
  }

  .hero-content h1 {
    font-size: 38px;
  }

  .hero-image,
  .hero-image img {
    min-height: 565px;
  }
}

/* ===== ТЕЛЕФОН ===== */

@media (max-width: 768px) {
  .hero {
    grid-template-columns: 1fr;
    min-height: auto;
    padding-top: 20px;
  }

  .hero-content {
    padding: 55px 24px;
  }
/* ===== ТЕЛЕФОН ===== */

@media (max-width: 768px) {
  .hero {
    grid-template-columns: 1fr;
    min-height: 0;
    padding-top: 0;
  }

  .hero-content {
    padding: 55px 15px 52px;
    align-items: stretch;
  }

  .hero-label {
    padding-left: 0;
    margin-bottom: 14px;
    font-size: 11px;
  }

  .hero-content h1 {
    padding-left: 0;
    margin-bottom: 16px;
    font-size: 28px;
    line-height: 1.08;
    letter-spacing: -0.7px;
  }

  .hero-content p {
    padding-left: 0;
    max-width: 100%;
    margin-bottom: 28px;
    font-size: 13px;
    line-height: 1.5;
  }

  .hero-buttons {
    padding-left: 0;
    display: flex;
    flex-direction: column;
    gap: 10px;
    width: 100%;
  }

  .hero-buttons a {
    width: 100%;
    height: 37px;
    box-sizing: border-box;
    font-size: 12px;
  }

  .primary-btn {
    position: relative;
  }

  .primary-btn i {
    position: absolute;
    right: 16px;
  }

  .hero-image {
    width: 100%;
    height: auto;
    min-height: 0;
  }

  .hero-image img {
    width: 100%;
    height: auto;
    min-height: 0;
    object-fit: cover;
  }
}
  .hero-content h1 {
    font-size: 36px;
  }

  .hero-content p {
    font-size: 15px;
  }

  .hero-image {
    height: 400px;
    min-height: 0;
  }

  .hero-image img {
    height: 100%;
    min-height: 0;
  }
}
</style>