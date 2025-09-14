"""
Integration Tests for Data Transformation and Database Integration

This module tests the complete data processing pipeline from FastF1 extraction
to database storage, including transformation, validation, and error handling.
"""

import unittest
from unittest.mock import Mock, patch, MagicMock
import psycopg2
from datetime import datetime
import json

from data_transformer import DataTransformer
from database_integration import DatabaseIntegration
from data_pipeline import DataProcessingPipeline
from models import RaceData, DriverData, ConstructorData, LapTimeData, TelemetryData, WeatherData


class TestDataTransformer(unittest.TestCase):
    """Test the data transformer functionality"""
    
    def setUp(self):
        self.transformer = DataTransformer()
    
    def test_transform_race_data(self):
        """Test race data transformation"""
        race_data = RaceData(
            id=1,
            name="Monaco Grand Prix",
            track="Circuit de Monaco",
            country="Monaco",
            country_code="MO",
            date=datetime(2024, 5, 26),
            session_type="Race",
            weather=WeatherData(25.0, 60.0, 5.0, "sunny"),
            status="completed"
        )
        
        transformed = self.transformer.transform_race_data(race_data)
        
        self.assertEqual(transformed["id"], 1)
        self.assertEqual(transformed["name"], "Monaco Grand Prix")
        self.assertEqual(transformed["track"], "Circuit de Monaco")
        self.assertEqual(transformed["country"], "Monaco")
        self.assertEqual(transformed["country_code"], "MCO")
        self.assertEqual(transformed["session_type"], "Race")
        self.assertIn("weather", transformed)
        self.assertIn("created_at", transformed)
        self.assertIn("updated_at", transformed)
    
    def test_transform_driver_data(self):
        """Test driver data transformation"""
        driver_data = DriverData(
            id=1,
            name="Max Verstappen",
            abbreviation="VER",
            team="Red Bull Racing",
            number=1,
            nationality="NED",
            position=1,
            points=25,
            time="1:30:00",
            status="Finished"
        )
        
        transformed = self.transformer.transform_driver_data(driver_data, 1)
        
        self.assertEqual(transformed["id"], 1)
        self.assertEqual(transformed["name"], "Max Verstappen")
        self.assertEqual(transformed["team_id"], 1)  # Red Bull Racing
        self.assertEqual(transformed["number"], 1)
        self.assertEqual(transformed["nationality"], "NED")
        self.assertEqual(transformed["position"], 1)
        self.assertEqual(transformed["points"], 25)
    
    def test_transform_constructor_data(self):
        """Test constructor data transformation"""
        constructor_data = ConstructorData(
            id=1,
            name="Red Bull Racing",
            position=1,
            points=25,
            drivers=[],
            color="#3671C6",
            logo="https://example.com/redbull.png"
        )
        
        transformed = self.transformer.transform_constructor_data(constructor_data, 1)
        
        self.assertEqual(transformed["id"], 1)
        self.assertEqual(transformed["name"], "Red Bull Racing")
        self.assertEqual(transformed["color"], "#3671C6")
        self.assertEqual(transformed["position"], 1)
        self.assertEqual(transformed["points"], 25)
    
    def test_transform_lap_time_data(self):
        """Test lap time data transformation"""
        lap_time_data = LapTimeData(
            race_id=1,
            driver_id=1,
            driver_name="VER",
            lap_number=1,
            time=90.5,
            sector1=30.0,
            sector2=30.0,
            sector3=30.5,
            position=1,
            is_personal_best=True,
            compound="SOFT"
        )
        
        transformed = self.transformer.transform_lap_time_data(lap_time_data, 1)
        
        self.assertEqual(transformed["race_id"], 1)
        self.assertEqual(transformed["driver_id"], 1)
        self.assertEqual(transformed["lap_number"], 1)
        self.assertEqual(transformed["time"], 90.5)
        self.assertEqual(transformed["sector1"], 30.0)
        self.assertEqual(transformed["sector2"], 30.0)
        self.assertEqual(transformed["sector3"], 30.5)
        self.assertEqual(transformed["position"], 1)
        self.assertTrue(transformed["is_personal_best"])
    
    def test_transform_telemetry_data(self):
        """Test telemetry data transformation"""
        telemetry_data = TelemetryData(
            race_id=1,
            driver_id=1,
            driver_name="VER",
            distance=100.0,
            speed=200.0,
            throttle=80.0,
            brake=0.0,
            gear=6,
            rpm=12000,
            timestamp=datetime.now()
        )
        
        transformed = self.transformer.transform_telemetry_data(telemetry_data, 1)
        
        self.assertEqual(transformed["race_id"], 1)
        self.assertEqual(transformed["driver_id"], 1)
        self.assertEqual(transformed["distance"], 100.0)
        self.assertEqual(transformed["speed"], 200.0)
        self.assertEqual(transformed["throttle"], 80.0)
        self.assertEqual(transformed["brake"], 0.0)
        self.assertEqual(transformed["gear"], 6)
        self.assertEqual(transformed["rpm"], 12000)
    
    def test_data_validation(self):
        """Test data validation"""
        # Test valid race data
        valid_race = {
            "id": 1,
            "name": "Monaco Grand Prix",
            "track": "Circuit de Monaco",
            "country": "Monaco",
            "date": datetime.now(),
            "session_type": "Race"
        }
        
        is_valid, errors = self.transformer.validate_transformed_data(valid_race, "race")
        self.assertTrue(is_valid)
        self.assertEqual(len(errors), 0)
        
        # Test invalid race data
        invalid_race = {
            "id": 1,
            "name": "",  # Empty name
            "track": "Circuit de Monaco",
            "country": "Monaco",
            "date": None,  # No date
            "session_type": "Invalid"  # Invalid session type
        }
        
        is_valid, errors = self.transformer.validate_transformed_data(invalid_race, "race")
        self.assertFalse(is_valid)
        self.assertGreater(len(errors), 0)


class TestDatabaseIntegration(unittest.TestCase):
    """Test the database integration functionality"""
    
    def setUp(self):
        # Mock database connection parameters
        self.db_params = {
            "host": "localhost",
            "port": 5432,
            "database": "test_db",
            "user": "test_user",
            "password": "test_password"
        }
        
        # Mock the database integration
        with patch('database_integration.SimpleConnectionPool'):
            self.db_integration = DatabaseIntegration(self.db_params)
    
    @patch('database_integration.psycopg2.connect')
    def test_insert_race_data(self, mock_connect):
        """Test race data insertion"""
        # Mock database connection and cursor
        mock_conn = Mock()
        mock_cursor = Mock()
        mock_conn.cursor.return_value.__enter__.return_value = mock_cursor
        mock_cursor.fetchone.return_value = None  # No existing race
        mock_cursor.fetchone.side_effect = [None, (1,)]  # No existing race, then return new ID
        
        mock_connect.return_value = mock_conn
        
        race_data = {
            "id": 1,
            "name": "Monaco Grand Prix",
            "track": "Circuit de Monaco",
            "country": "Monaco",
            "country_code": "MCO",
            "date": datetime.now(),
            "session_type": "Race",
            "weather": {"temperature": 25.0, "humidity": 60.0, "wind_speed": 5.0, "condition": "sunny"},
            "created_at": datetime.now(),
            "updated_at": datetime.now()
        }
        
        result = self.db_integration.insert_race_data(race_data)
        self.assertEqual(result, 1)
    
    @patch('database_integration.psycopg2.connect')
    def test_batch_insert_lap_times(self, mock_connect):
        """Test batch lap times insertion"""
        # Mock database connection and cursor
        mock_conn = Mock()
        mock_cursor = Mock()
        mock_conn.cursor.return_value.__enter__.return_value = mock_cursor
        
        mock_connect.return_value = mock_conn
        
        lap_times_data = [
            {
                "race_id": 1,
                "driver_id": 1,
                "lap_number": 1,
                "time": 90.5,
                "sector1": 30.0,
                "sector2": 30.0,
                "sector3": 30.5,
                "position": 1,
                "is_personal_best": True,
                "created_at": datetime.now()
            },
            {
                "race_id": 1,
                "driver_id": 1,
                "lap_number": 2,
                "time": 89.5,
                "sector1": 29.5,
                "sector2": 30.0,
                "sector3": 30.0,
                "position": 1,
                "is_personal_best": True,
                "created_at": datetime.now()
            }
        ]
        
        result = self.db_integration.batch_insert_lap_times(lap_times_data)
        self.assertEqual(result, 2)


class TestDataProcessingPipeline(unittest.TestCase):
    """Test the complete data processing pipeline"""
    
    def setUp(self):
        # Mock database connection parameters
        self.db_params = {
            "host": "localhost",
            "port": 5432,
            "database": "test_db",
            "user": "test_user",
            "password": "test_password"
        }
        
        # Mock the pipeline components
        with patch('data_pipeline.FastF1DataExtractor'), \
             patch('data_pipeline.DatabaseIntegration'):
            self.pipeline = DataProcessingPipeline(self.db_params)
    
    @patch('data_pipeline.DataProcessingPipeline.extractor')
    @patch('data_pipeline.DataProcessingPipeline.database')
    def test_process_race(self, mock_db, mock_extractor):
        """Test complete race processing"""
        # Mock extracted data
        mock_race = RaceData(
            id=1,
            name="Monaco Grand Prix",
            track="Circuit de Monaco",
            country="Monaco",
            country_code="MO",
            date=datetime(2024, 5, 26),
            session_type="Race",
            weather=WeatherData(25.0, 60.0, 5.0, "sunny"),
            status="completed"
        )
        
        mock_driver = DriverData(
            id=1,
            name="Max Verstappen",
            abbreviation="VER",
            team="Red Bull Racing",
            number=1,
            nationality="NED",
            position=1,
            points=25,
            time="1:30:00",
            status="Finished"
        )
        
        mock_constructor = ConstructorData(
            id=1,
            name="Red Bull Racing",
            position=1,
            points=25,
            drivers=[],
            color="#3671C6",
            logo="https://example.com/redbull.png"
        )
        
        mock_lap_time = LapTimeData(
            race_id=1,
            driver_id=1,
            driver_name="VER",
            lap_number=1,
            time=90.5,
            sector1=30.0,
            sector2=30.0,
            sector3=30.5,
            position=1,
            is_personal_best=True,
            compound="SOFT"
        )
        
        mock_telemetry = TelemetryData(
            race_id=1,
            driver_id=1,
            driver_name="VER",
            distance=100.0,
            speed=200.0,
            throttle=80.0,
            brake=0.0,
            gear=6,
            rpm=12000,
            timestamp=datetime.now()
        )
        
        # Configure mocks
        mock_extractor.get_race_data.return_value = mock_race
        mock_extractor.get_drivers_data.return_value = [mock_driver]
        mock_extractor.get_constructors_data.return_value = [mock_constructor]
        mock_extractor.get_lap_times_data.return_value = [mock_lap_time]
        mock_extractor.get_telemetry_data.return_value = [mock_telemetry]
        
        mock_db.process_race_data.return_value = {
            "race_id": 1,
            "constructors_inserted": 1,
            "drivers_inserted": 1,
            "lap_times_inserted": 1,
            "telemetry_points_inserted": 1,
            "status": "success"
        }
        
        # Test race processing
        result = self.pipeline.process_race(2024, 1, 'R')
        
        self.assertEqual(result["race_id"], 1)
        self.assertEqual(result["constructors_inserted"], 1)
        self.assertEqual(result["drivers_inserted"], 1)
        self.assertEqual(result["lap_times_inserted"], 1)
        self.assertEqual(result["telemetry_points_inserted"], 1)
        self.assertEqual(result["status"], "success")
    
    def test_processing_stats(self):
        """Test processing statistics"""
        # Reset stats
        self.pipeline.reset_stats()
        
        # Check initial stats
        stats = self.pipeline.get_processing_stats()
        self.assertEqual(stats["races_processed"], 0)
        self.assertEqual(stats["errors"], 0)
        
        # Simulate processing
        self.pipeline.stats["races_processed"] = 5
        self.pipeline.stats["drivers_processed"] = 20
        self.pipeline.stats["errors"] = 1
        
        stats = self.pipeline.get_processing_stats()
        self.assertEqual(stats["races_processed"], 5)
        self.assertEqual(stats["drivers_processed"], 20)
        self.assertEqual(stats["errors"], 1)
        self.assertEqual(stats["success_rate"], 83.33)  # 5/(5+1) * 100


class TestDataValidation(unittest.TestCase):
    """Test data validation functionality"""
    
    def setUp(self):
        self.transformer = DataTransformer()
    
    def test_race_data_validation(self):
        """Test race data validation"""
        # Valid race data
        valid_race = {
            "id": 1,
            "name": "Monaco Grand Prix",
            "track": "Circuit de Monaco",
            "country": "Monaco",
            "date": datetime.now(),
            "session_type": "Race"
        }
        
        is_valid, errors = self.transformer.validate_transformed_data(valid_race, "race")
        self.assertTrue(is_valid)
        self.assertEqual(len(errors), 0)
        
        # Invalid race data
        invalid_race = {
            "id": 1,
            "name": "",  # Empty name
            "track": "Circuit de Monaco",
            "country": "Monaco",
            "date": None,  # No date
            "session_type": "Invalid"  # Invalid session type
        }
        
        is_valid, errors = self.transformer.validate_transformed_data(invalid_race, "race")
        self.assertFalse(is_valid)
        self.assertGreater(len(errors), 0)
    
    def test_driver_data_validation(self):
        """Test driver data validation"""
        # Valid driver data
        valid_driver = {
            "id": 1,
            "name": "Max Verstappen",
            "team_id": 1,
            "number": 1,
            "points": 25,
            "position": 1
        }
        
        is_valid, errors = self.transformer.validate_transformed_data(valid_driver, "driver")
        self.assertTrue(is_valid)
        self.assertEqual(len(errors), 0)
        
        # Invalid driver data
        invalid_driver = {
            "id": 1,
            "name": "",  # Empty name
            "team_id": None,  # No team ID
            "number": 100,  # Invalid number
            "points": -10,  # Negative points
            "position": 0  # Invalid position
        }
        
        is_valid, errors = self.transformer.validate_transformed_data(invalid_driver, "driver")
        self.assertFalse(is_valid)
        self.assertGreater(len(errors), 0)
    
    def test_telemetry_data_validation(self):
        """Test telemetry data validation"""
        # Valid telemetry data
        valid_telemetry = {
            "race_id": 1,
            "driver_id": 1,
            "distance": 100.0,
            "speed": 200.0,
            "throttle": 80.0,
            "brake": 0.0,
            "gear": 6,
            "rpm": 12000
        }
        
        is_valid, errors = self.transformer.validate_transformed_data(valid_telemetry, "telemetry")
        self.assertTrue(is_valid)
        self.assertEqual(len(errors), 0)
        
        # Invalid telemetry data
        invalid_telemetry = {
            "race_id": None,  # No race ID
            "driver_id": None,  # No driver ID
            "distance": -100.0,  # Negative distance
            "speed": -200.0,  # Negative speed
            "throttle": 150.0,  # Invalid throttle
            "brake": -50.0,  # Invalid brake
            "gear": 10,  # Invalid gear
            "rpm": -1000  # Negative RPM
        }
        
        is_valid, errors = self.transformer.validate_transformed_data(invalid_telemetry, "telemetry")
        self.assertFalse(is_valid)
        self.assertGreater(len(errors), 0)


if __name__ == '__main__':
    # Create test suite
    test_suite = unittest.TestSuite()
    
    # Add test cases
    test_suite.addTest(unittest.makeSuite(TestDataTransformer))
    test_suite.addTest(unittest.makeSuite(TestDatabaseIntegration))
    test_suite.addTest(unittest.makeSuite(TestDataProcessingPipeline))
    test_suite.addTest(unittest.makeSuite(TestDataValidation))
    
    # Run tests
    runner = unittest.TextTestRunner(verbosity=2)
    result = runner.run(test_suite)
    
    # Print summary
    print(f"\nTests run: {result.testsRun}")
    print(f"Failures: {len(result.failures)}")
    print(f"Errors: {len(result.errors)}")
    
    if result.failures:
        print("\nFailures:")
        for test, traceback in result.failures:
            print(f"  {test}: {traceback}")
    
    if result.errors:
        print("\nErrors:")
        for test, traceback in result.errors:
            print(f"  {test}: {traceback}")
