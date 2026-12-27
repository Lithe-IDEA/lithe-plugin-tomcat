plugins {
    id("war")
}

group = "{{field.groupId}}"
version = "1.0-SNAPSHOT"

repositories {
    mavenCentral()
}

java {
    sourceCompatibility = JavaVersion.VERSION_11
    targetCompatibility = JavaVersion.VERSION_11
}

dependencies {
    providedCompile("{{field.api}}.servlet:{{field.api}}.servlet-api:{{#field.api=jakarta}}6.0.0{{/field.api}}{{#field.api=javax}}4.0.1{{/field.api}}")
}
